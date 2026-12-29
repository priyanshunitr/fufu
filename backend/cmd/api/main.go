package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"slices"
	"strings"
	"syscall"
	"time"

	"fufu/backend/internal/config"
	"fufu/backend/internal/controllers"
	"fufu/backend/internal/database"
	"fufu/backend/internal/httpapi"
	"fufu/backend/internal/mailer"
	"fufu/backend/internal/media"
	"fufu/backend/internal/services"
	"fufu/backend/migrations"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

const apiPrefix = "/api/v1"

func main() {
	if err := run(); err != nil {
		slog.Error("API stopped", "error", err)
		os.Exit(1)
	}
}

func run() error {
	// Run from backend/. Real environment variables take precedence over .env.
	if err := godotenv.Load(".env"); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("could not load backend .env file")
	}
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	pool, err := database.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()
	if len(cfg.AuthSecret) < 32 || strings.HasPrefix(cfg.AuthSecret, "replace-") {
		return fmt.Errorf("set AUTH_SECRET to a random value of at least 32 characters")
	}
	if err := migrations.Check(ctx, pool); err != nil {
		return err
	}
	storageCtx, cancelStorage := context.WithTimeout(ctx, 25*time.Second)
	store, err := media.NewStore(storageCtx, media.Settings{
		Driver: cfg.MediaStorage, LocalDir: cfg.MediaDir,
		CloudName: cfg.CloudinaryCloudName, APIKey: cfg.CloudinaryAPIKey,
		APISecret: cfg.CloudinaryAPISecret, Prefix: cfg.CloudinaryPrefix,
	})
	cancelStorage()
	if err != nil {
		return err
	}
	secure := cfg.Environment != "development"
	if secure {
		gin.SetMode(gin.ReleaseMode)
	}
	features := services.New(pool, services.Options{
		LocalSignIn:    cfg.AuthMode == "local",
		PasswordSignIn: cfg.AuthMode == "password",
		Secret:         cfg.AuthSecret,
		SecureCookies:  secure,
		MediaDir:       cfg.MediaDir,
		MediaStore:     store,
		BlockedTerms:   cfg.BlockedTerms,
		Mailer: mailer.SMTP{
			Host: cfg.SMTPHost, Port: cfg.SMTPPort, From: cfg.SMTPFrom,
			Username: cfg.SMTPUsername, Password: cfg.SMTPPassword, RequireTLS: secure,
		},
	})
	router := newAPIRouter(features)

	server := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           newHTTPHandler(pool, cfg.AllowedOrigins, router),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      20 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	return serve(ctx, server, cfg.Port)
}

func newHTTPHandler(db httpapi.Database, allowedOrigins []string, router *gin.Engine) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health/live", httpapi.Live)
	mux.HandleFunc("GET /health/ready", httpapi.Ready(db))
	mux.HandleFunc(apiPrefix+"/", func(w http.ResponseWriter, r *http.Request) {
		// Gin matches methods exactly. Let net/http suppress the HEAD response body.
		if r.Method == http.MethodHead {
			r = r.Clone(r.Context())
			r.Method = http.MethodGet
		}
		router.ServeHTTP(w, r)
	})
	return httpapi.WithCORS(allowedOrigins, mux)
}

func newAPIRouter(s *services.Services) *gin.Engine {
	router := gin.New()
	router.RedirectTrailingSlash = false
	router.HandleMethodNotAllowed = true
	router.UseEscapedPath = true
	router.NoRoute(func(ctx *gin.Context) { http.NotFound(ctx.Writer, ctx.Request) })
	router.NoMethod(methodNotAllowed)

	public := router.Group(apiPrefix, controllers.RequestTimeout)
	signedIn := public.Group("", controllers.Authenticate(s.Session, false))
	adult := public.Group("", controllers.Authenticate(s.Session, true))

	accounts := &controllers.AccountController{Service: s.Account}
	accounts.InitAccountControllerRoutes(public, signedIn, adult)
	if s.Account.AuthMode() == "password" {
		passwords := &controllers.PasswordController{Service: s.Password}
		passwords.InitPasswordControllerRoutes(public, signedIn)
	}

	dating := &controllers.DatingController{Service: s.Dating}
	dating.InitDatingControllerRoutes(adult)

	chat := &controllers.ChatController{Service: s.Chat}
	chat.InitChatControllerRoutes(adult)

	photos := &controllers.MediaController{Service: s.Media}
	photos.InitMediaControllerRoutes(adult)

	communities := &controllers.CommunityController{Service: s.Community}
	communities.InitCommunityControllerRoutes(adult)

	comments := &controllers.CommentController{Service: s.Comment}
	comments.InitCommentControllerRoutes(adult)

	admin := &controllers.CommunityAdminController{Service: s.CommunityAdmin}
	admin.InitCommunityAdminControllerRoutes(adult)

	trust := &controllers.TrustController{Service: s.Trust}
	trust.InitTrustControllerRoutes(adult)

	lifecycle := &controllers.LifecycleController{Service: s.Lifecycle}
	lifecycle.InitLifecycleControllerRoutes(public, signedIn, adult)

	operations := &controllers.OperationsController{Service: s.Operations}
	operations.InitOperationsControllerRoutes(adult)
	return router
}

// Preserve net/http's sorted Allow header, including implicit HEAD support.
func methodNotAllowed(ctx *gin.Context) {
	methods := strings.Split(ctx.Writer.Header().Get("Allow"), ", ")
	if slices.Contains(methods, http.MethodGet) {
		methods = append(methods, http.MethodHead)
	}
	slices.Sort(methods)
	ctx.Header("Allow", strings.Join(methods, ", "))
	http.Error(ctx.Writer, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
}

func serve(ctx context.Context, server *http.Server, port string) error {
	errCh := make(chan error, 1)
	go func() {
		slog.Info("API starting", "port", port)
		errCh <- server.ListenAndServe()
	}()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
		slog.Info("API shutting down")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			_ = server.Close()
			return fmt.Errorf("shutdown: %w", err)
		}
		if err := <-errCh; !errors.Is(err, http.ErrServerClosed) {
			return err
		}
		return nil
	}
}
