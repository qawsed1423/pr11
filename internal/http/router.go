package httpx

import (
	"github.com/go-chi/chi/v5"

	"example.com/pr11/internal/http/handlers"
)

func NewRouter(h *handlers.Handler) *chi.Mux {
	r := chi.NewRouter()
	r.Post("/api/v1/notes", h.CreateNote)
	r.Get("/api/v1/notes", h.ListNotes)       // добавлено
	r.Get("/api/v1/notes/{id}", h.GetNote)    // добавлено
	r.Patch("/api/v1/notes/{id}", h.UpdateNote) // добавлено
	r.Delete("/api/v1/notes/{id}", h.DeleteNote) // добавлено
	return r
}
