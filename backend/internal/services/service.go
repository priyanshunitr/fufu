// Package services applies business rules and coordinates repository transactions.
package services

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"fufu/backend/internal/media"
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

type dependencies struct {
	DB      *pgxpool.Pool
	Options Options
}

// Services wires each feature once. Only explicitly linked services can call one another.
type Services struct {
	Account        *AccountService
	Password       *PasswordService
	Dating         *DatingService
	Chat           *ChatService
	Media          *MediaService
	Community      *CommunityService
	Comment        *CommentService
	CommunityAdmin *CommunityAdminService
	Trust          *TrustService
	Lifecycle      *LifecycleService
	Operations     *OperationsService
	Session        *SessionService
	Cleanup        *CleanupService
}

func New(db *pgxpool.Pool, options Options) *Services {
	if options.MediaStore == nil {
		options.MediaStore = media.Local{Dir: options.MediaDir}
	}
	deps := &dependencies{DB: db, Options: options}
	account := &AccountService{dependencies: deps}
	media := &MediaService{dependencies: deps}
	chat := &ChatService{dependencies: deps}
	community := &CommunityService{dependencies: deps}
	return &Services{
		Account:        account,
		Password:       &PasswordService{dependencies: deps, account: account},
		Dating:         &DatingService{dependencies: deps},
		Chat:           chat,
		Media:          media,
		Community:      community,
		Comment:        &CommentService{dependencies: deps, community: community},
		CommunityAdmin: &CommunityAdminService{dependencies: deps},
		Trust:          &TrustService{dependencies: deps, chat: chat, community: community, media: media},
		Lifecycle:      &LifecycleService{dependencies: deps},
		Operations:     &OperationsService{dependencies: deps},
		Session:        &SessionService{dependencies: deps},
		Cleanup:        &CleanupService{dependencies: deps},
	}
}

type Failure struct {
	Status        int
	Code, Message string
}

func (e Failure) Error() string { return e.Message }

func Bad(message string) error { return Failure{400, "invalid_input", message} }

// AsFailure recognizes errors that can be safely returned to a client.
func AsFailure(err error) (Failure, bool) {
	var dbError *pgconn.PgError
	if errors.Is(err, pgx.ErrNoRows) {
		return Missing, true
	}
	if errors.As(err, &dbError) && dbError.Code == "23505" {
		return Failure{409, "already_exists", "This item already exists."}, true
	}
	var f Failure
	ok := errors.As(err, &f)
	return f, ok
}

var forbidden = Failure{403, "forbidden", "This action is not available."}
var Missing = Failure{404, "not_found", "This item is not available."}
var uuidPattern = regexp.MustCompile(`^[a-fA-F0-9]{8}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{12}$`)

func validID(s string) bool { return uuidPattern.MatchString(s) }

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
