package handlers

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"time"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/monirz/goreact/backend"
	"github.com/monirz/goreact/backend/config"
	"github.com/monirz/goreact/backend/middleware"
	"github.com/monirz/goreact/backend/slack"
	"github.com/monirz/goreact/backend/sqlite"
	"go.uber.org/zap"
)

type Server struct {
	db     *sql.DB
	router *chi.Mux
	Config *config.Config

	UserService     backend.UserService
	AuthService     backend.AuthService
	FeedbackService backend.FeedbackService
	SlackClient     slack.Client

	logger *zap.Logger
}

func NewServer(db *sql.DB) *Server {
	s := &Server{}

	s.router = chi.NewRouter()
	s.db = db
	s.logger, _ = zap.NewDevelopment()

	s.router.Use(chimiddleware.Logger)
	s.router.Use(chimiddleware.Recoverer)
	s.router.Use(corsMiddleware)

	s.router.Get("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Rizon API"))
	})

	s.router.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("ok"))
	})

	// Deep link redirect - opens app on phone, shows instructions on desktop
	s.router.Get("/auth/open", func(w http.ResponseWriter, r *http.Request) {
		token := r.URL.Query().Get("token")
		deepLink := "rizon://auth?token=" + token

		html := `<!DOCTYPE html>
<html>
<head>
    <meta http-equiv="refresh" content="0;url=` + deepLink + `">
    <title>Opening Rizon...</title>
</head>
<body>
    <p>Opening Rizon app...</p>
    <p>If the app doesn't open, <a href="` + deepLink + `">tap here</a></p>
</body>
</html>`
		w.Header().Set("Content-Type", "text/html")
		w.Write([]byte(html))
	})

	return s
}

func (s *Server) SetupRoutes() {
	s.router.Route("/api/v1", func(r chi.Router) {
		r.Post("/auth/request-link", s.RequestLoginLink)
		r.Post("/auth/verify", s.VerifyLoginLink)

		r.Group(func(r chi.Router) {
			r.Use(middleware.Auth(s.Config.JWTSecret))
			r.Post("/feedback", s.SubmitFeedback)
			r.Get("/user/me", s.GetCurrentUser)
		})
	})
}

func (s *Server) Run() {
	s.UserService = sqlite.NewUserService(s.db)
	s.AuthService = sqlite.NewAuthService(s.db, s.Config.TokenExpiryMin)
	s.FeedbackService = sqlite.NewFeedbackService(s.db)
	s.SlackClient = slack.NewMockClient()

	s.SetupRoutes()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt)

	addr := fmt.Sprintf(":%s", s.Config.Port)

	srv := &http.Server{
		Addr:    addr,
		Handler: s.router,
	}

	go func() {
		log.Printf("Starting server on %s", addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Printf("Server error: %v", err)
			os.Exit(1)
		}
	}()

	<-stop

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("Server shutdown error: %v", err)
	}

	log.Println("Server stopped")
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}
