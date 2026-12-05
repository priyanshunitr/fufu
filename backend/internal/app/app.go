package app

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"fufu/backend/internal/media"
	"io"
	"log/slog"
	"net"
	"net/http"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Mailer interface {
	SendCode(context.Context, string, string) error
}
type Options struct {
	LocalSignIn    bool
	PasswordSignIn bool
	Secret         string
	SecureCookies  bool
	MediaDir       string
	MediaStore     media.Store
	Mailer         Mailer
	BlockedTerms   []string
}
type App struct {
	DB      *pgxpool.Pool
	Options Options
	Mux     *http.ServeMux
}
type identity struct {
	ID, SessionID, Role, CSRF string
	Adult, Elevated           bool
}
type identityKey struct{}
type endpoint func(http.ResponseWriter, *http.Request) error
type failure struct {
	Status        int
	Code, Message string
}

func (e failure) Error() string { return e.Message }
func bad(message string) error  { return failure{400, "invalid_input", message} }

var forbidden = failure{403, "forbidden", "This action is not available."}
var missing = failure{404, "not_found", "This item is not available."}
var uuidPattern = regexp.MustCompile(`^[a-fA-F0-9]{8}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{12}$`)

func validID(s string) bool        { return uuidPattern.MatchString(s) }
func who(r *http.Request) identity { return r.Context().Value(identityKey{}).(identity) }
func token() string {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return base64.RawURLEncoding.EncodeToString(b)
}
func digest(s string) []byte { v := sha256.Sum256([]byte(s)); return v[:] }
func bounded(s string, min, max int) bool {
	n := utf8.RuneCountInString(strings.TrimSpace(s))
	return n >= min && n <= max
}
func write(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}
func decode(w http.ResponseWriter, r *http.Request, dst any) error {
	if !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
		return bad("Send a JSON request.")
	}
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10))
	d.DisallowUnknownFields()
	if err := d.Decode(dst); err != nil {
		return bad("Check the request fields.")
	}
	if err := d.Decode(&struct{}{}); err != io.EOF {
		return bad("Send exactly one JSON object.")
	}
	return nil
}
func New(db *pgxpool.Pool, options Options) *App {
	if options.MediaStore == nil {
		options.MediaStore = media.Local{Dir: options.MediaDir}
	}
	a := &App{DB: db, Options: options, Mux: http.NewServeMux()}
	a.accountsRoutes()
	a.communityRoutes()
	a.datingRoutes()
	a.chatRoutes()
	a.lifecycleRoutes()
	a.operationsRoutes()
	return a
}
func (a *App) ServeHTTP(w http.ResponseWriter, r *http.Request) { a.Mux.ServeHTTP(w, r) }
func (a *App) route(pattern string, authenticated, adult bool, fn endpoint) {
	a.Mux.HandleFunc(pattern, func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
		defer cancel()
		r = r.WithContext(ctx)
		var err error
		if authenticated {
			r, err = a.authenticate(r, adult)
		}
		if err == nil && authenticated && r.Method != "GET" && r.Method != "HEAD" {
			err = a.limit(r, "write:"+who(r).ID, 120, time.Minute)
		}
		if err == nil {
			err = fn(w, r)
		}
		if err != nil {
			if errors.Is(err, context.Canceled) {
				return
			}
			var f failure
			var dbError *pgconn.PgError
			if errors.Is(err, pgx.ErrNoRows) {
				f = missing
			} else if errors.As(err, &dbError) && dbError.Code == "23505" {
				f = failure{409, "already_exists", "This item already exists."}
			} else if !errors.As(err, &f) {
				slog.Error("request failed", "route", pattern)
				f = failure{500, "internal_error", "Something went wrong. Please try again."}
			}
			write(w, f.Status, map[string]any{"error": map[string]string{"code": f.Code, "message": f.Message}})
		}
	})
}
func (a *App) authenticate(r *http.Request, adult bool) (*http.Request, error) {
	raw := ""
	cookieAuth := false
	if h := r.Header.Get("Authorization"); strings.HasPrefix(h, "Bearer ") {
		raw = strings.TrimPrefix(h, "Bearer ")
	} else if c, err := r.Cookie("fufu_session"); err == nil {
		raw = c.Value
		cookieAuth = true
	}
	if len(raw) < 32 || len(raw) > 128 {
		return r, failure{401, "unauthorized", "Please sign in."}
	}
	var id identity
	err := a.DB.QueryRow(r.Context(), `SELECT u.id,s.id,u.role,s.csrf_token,COALESCE(u.birth_date<=CURRENT_DATE-INTERVAL '18 years',false),COALESCE(s.admin_until>now(),false) FROM sessions s JOIN users u ON u.id=s.user_id WHERE s.token_hash=$1 AND s.expires_at>now() AND u.status='active'`, digest(raw)).Scan(&id.ID, &id.SessionID, &id.Role, &id.CSRF, &id.Adult, &id.Elevated)
	if errors.Is(err, pgx.ErrNoRows) {
		return r, failure{401, "unauthorized", "Your session has ended. Please sign in."}
	}
	if err != nil {
		return r, err
	}
	if cookieAuth && r.Method != "GET" && r.Method != "HEAD" && r.Header.Get("X-CSRF-Token") != id.CSRF {
		return r, forbidden
	}
	if adult && !id.Adult {
		return r, failure{403, "onboarding_required", "Complete your adult profile first."}
	}
	return r.WithContext(context.WithValue(r.Context(), identityKey{}, id)), nil
}
func (a *App) limit(r *http.Request, key string, max int, window time.Duration) error {
	key = fmt.Sprintf("%s:%d", key, time.Now().Unix()/int64(window.Seconds()))
	var hits int
	err := a.DB.QueryRow(r.Context(), `INSERT INTO request_limits(key,hits,expires_at) VALUES($1,1,now()+$2::interval) ON CONFLICT(key) DO UPDATE SET hits=request_limits.hits+1 RETURNING hits`, key, fmt.Sprintf("%d seconds", int(window.Seconds()*2))).Scan(&hits)
	if err != nil {
		return err
	}
	if hits > max {
		return failure{429, "rate_limited", "Please wait before trying again."}
	}
	return nil
}
func remoteIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}
func (a *App) object(w http.ResponseWriter, r *http.Request, query string, args ...any) error {
	var data json.RawMessage
	if err := a.DB.QueryRow(r.Context(), query, args...).Scan(&data); err != nil {
		return err
	}
	write(w, 200, data)
	return nil
}
func (a *App) items(w http.ResponseWriter, r *http.Request, query string, args ...any) error {
	rows, err := a.DB.Query(r.Context(), query, args...)
	if err != nil {
		return err
	}
	defer rows.Close()
	items := []json.RawMessage{}
	for rows.Next() {
		var v json.RawMessage
		if err = rows.Scan(&v); err != nil {
			return err
		}
		items = append(items, v)
	}
	if err = rows.Err(); err != nil {
		return err
	}
	write(w, 200, map[string]any{"items": items, "next_cursor": nil})
	return nil
}
func (a *App) staff(r *http.Request) error {
	id := who(r)
	if id.Role == "member" {
		return forbidden
	}
	if !id.Elevated {
		return failure{403, "step_up_required", "Verify your authenticator code to open moderation."}
	}
	return nil
}
