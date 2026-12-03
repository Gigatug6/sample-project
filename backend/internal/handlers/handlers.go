// Package handlers implements the HTTP API.
package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5/pgxpool"

	"tutorialsite/internal/auth"
	"tutorialsite/internal/middleware"
)

// API groups the dependencies shared by all handlers.
type API struct {
	DB   *pgxpool.Pool
	Auth *auth.Manager
}

// Router builds the HTTP router with all routes mounted under /api.
func (a *API) Router() http.Handler {
	r := chi.NewRouter()
	r.Use(chimw.RequestID, chimw.Recoverer, middleware.Logger)

	r.Route("/api", func(r chi.Router) {
		r.Use(middleware.LimitBody(1<<20), middleware.RequireJSON)

		r.Get("/health", a.Health)
		r.Get("/ready", a.Ready)

		r.Post("/auth/register", a.Register)
		r.Post("/auth/login", a.Login)
		r.Post("/auth/logout", a.Logout)

		// Tutorials are public: no account needed to read them.
		r.Get("/tutorials", a.ListTutorials)
		r.Get("/tutorials/{slug}", a.GetTutorial)

		// Everything below requires a valid session.
		r.Group(func(r chi.Router) {
			r.Use(middleware.RequireAuth(a.Auth))
			r.Get("/auth/me", a.Me)

			r.Get("/preferences", a.GetPreferences)
			r.Put("/preferences", a.PutPreferences)
			r.Delete("/preferences", a.DeleteAllPreferences)
			r.Delete("/preferences/{key}", a.DeletePreference)
		})
	})
	return r
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
