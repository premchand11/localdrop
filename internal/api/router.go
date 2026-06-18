package api

import "github.com/go-chi/chi/v5"

func Router() chi.Router {
	r := chi.NewRouter()
	r.Get("/health", HealthCheck)
	return r
}
