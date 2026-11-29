// Package api implements the HTTP API of smart-laundry.
package api

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"github.com/Neiz-Kap/smart-laundry/internal/store"
)

// Server holds the dependencies of the HTTP handlers.
type Server struct {
	Logger *slog.Logger
	Store  *store.Store
	// SessionSecret is the HMAC key for session token hashes.
	SessionSecret []byte
	// SecureCookie forces the Secure flag on the session cookie, for
	// deployments behind an HTTPS reverse proxy.
	SecureCookie bool
	// UploadDir is where item photos are stored.
	UploadDir string
	// Static serves the SPA for every non-/api path. May be nil.
	Static http.Handler
	// Now returns the current time; defaults to time.Now.
	Now func() time.Time
}

func (s *Server) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

func (s *Server) logger() *slog.Logger {
	if s.Logger != nil {
		return s.Logger
	}
	return slog.Default()
}

// Handler builds the root HTTP handler.
func (s *Server) Handler() http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RequestID, middleware.RealIP, s.logRequests, middleware.Recoverer)

	r.Route("/api", func(r chi.Router) {
		r.Use(noStore)
		r.Get("/health", s.health)
		r.NotFound(func(w http.ResponseWriter, _ *http.Request) {
			writeError(w, http.StatusNotFound, "не найдено")
		})
		r.MethodNotAllowed(func(w http.ResponseWriter, _ *http.Request) {
			writeError(w, http.StatusMethodNotAllowed, "метод не поддерживается")
		})

		r.Post("/households", s.createHousehold)
		r.Get("/invites/{token}", s.getInvite)
		r.Post("/invites/{token}/accept", s.acceptInvite)

		r.Group(func(r chi.Router) {
			r.Use(s.requireUser)
			r.Get("/me", s.me)
			r.Post("/logout", s.logout)
			r.Post("/households/{id}/invites", s.createInvite)
			s.routes(r)
		})
	})

	if s.Static != nil {
		r.Handle("/*", s.Static)
	}
	return r
}

func noStore(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		next.ServeHTTP(w, r)
	})
}

func (s *Server) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) internalError(w http.ResponseWriter, r *http.Request, err error) {
	s.logger().Error("request failed", "method", r.Method, "path", r.URL.Path, "err", err)
	writeError(w, http.StatusInternalServerError, "внутренняя ошибка сервера")
}

func (s *Server) logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
		next.ServeHTTP(ww, r)
		s.logger().Debug("http", "method", r.Method, "path", r.URL.Path, "status", ww.Status())
	})
}
