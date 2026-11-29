package api

import "github.com/go-chi/chi/v5"

// routes registers the authenticated domain routes.
func (s *Server) routes(r chi.Router) {
	r.Get("/items/{id}", s.getItem)
}
