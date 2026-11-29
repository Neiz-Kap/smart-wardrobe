package api

import "github.com/go-chi/chi/v5"

// routes registers the authenticated domain routes.
func (s *Server) routes(r chi.Router) {
	r.Get("/catalog", s.catalog)

	r.Get("/items", s.listItems)
	r.Post("/items", s.createItem)
	r.Get("/items/{id}", s.getItem)
	r.Put("/items/{id}", s.updateItem)
	r.Delete("/items/{id}", s.deleteItem)
	r.Post("/items/{id}/wear", s.wearItem)
	r.Post("/items/{id}/dirty", s.markDirty)
	r.Post("/items/{id}/clean", s.markClean)
	r.Post("/items/{id}/photo", s.uploadPhoto)
	r.Get("/uploads/{file}", s.servePhoto)
}
