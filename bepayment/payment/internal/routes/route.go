package routes

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

func Route() http.Handler {
	r := chi.NewRouter()

	r.Post("/orders/create", func(w http.ResponseWriter, r *http.Request) {
	})

	return r
}
