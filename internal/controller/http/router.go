package http

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"documents/internal/controller/http/v1"
	"documents/internal/usecase"
)

func NewRouter(uc *usecase.UseCase) http.Handler {
	h := v1.New(uc)
	r := chi.NewRouter()
	r.Use(middleware.Recoverer)
	r.NotFound(v1.StatusError(http.StatusNotFound))
	r.MethodNotAllowed(v1.StatusError(http.StatusMethodNotAllowed))

	r.Route("/api", func(r chi.Router) {
		r.Post("/register", h.Register)
		r.Post("/auth", h.Auth)
		r.Delete("/auth/{token}", h.Logout)

		r.Post("/docs", h.CreateDocument)
		r.Get("/docs", h.GetDocuments)
		r.Head("/docs", h.GetDocuments)
		r.Get("/docs/{id}", h.GetDocument)
		r.Head("/docs/{id}", h.GetDocument)
		r.Delete("/docs/{id}", h.DeleteDocument)
	})

	return r
}
