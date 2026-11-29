// Package api implements the HTTP API of smart-laundry.
package api

import (
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"github.com/oneivan/smart-laundry/internal/store"
)

// Server holds the dependencies of the HTTP handlers.
type Server struct {
	Logger *slog.Logger
	Store  *store.Store
	// Static serves the SPA for every non-/api path. May be nil.
	Static http.Handler
}

// Handler builds the root HTTP handler.
func (s *Server) Handler() http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RequestID, middleware.RealIP, s.logRequests, middleware.Recoverer)

	r.Route("/api", func(r chi.Router) {
		r.Get("/health", s.health)
		r.NotFound(func(w http.ResponseWriter, _ *http.Request) {
			writeError(w, http.StatusNotFound, "не найдено")
		})
	})

	if s.Static != nil {
		r.Handle("/*", s.Static)
	}
	return r
}

func (s *Server) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
		next.ServeHTTP(ww, r)
		if s.Logger != nil {
			s.Logger.Debug("http", "method", r.Method, "path", r.URL.Path, "status", ww.Status())
		}
	})
}
