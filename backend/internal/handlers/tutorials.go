package handlers

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
)

type tutorialSummary struct {
	Slug      string `json:"slug"`
	Title     string `json:"title"`
	Summary   string `json:"summary"`
	Category  string `json:"category"`
	StepCount int    `json:"stepCount"`
	// Variables the reader can customise; values live in a browser cookie.
	Variables json.RawMessage `json:"variables"`
}

type stepResponse struct {
	Position int    `json:"position"`
	Title    string `json:"title"`
	BodyMD   string `json:"bodyMd"`
}

type tutorialDetail struct {
	tutorialSummary
	Steps []stepResponse `json:"steps"`
}

// ListTutorials returns all tutorials ordered by position.
func (a *API) ListTutorials(w http.ResponseWriter, r *http.Request) {
	rows, err := a.DB.Query(r.Context(), `
		SELECT t.slug, t.title, t.summary, t.category, count(s.id), t.variables
		FROM tutorials t LEFT JOIN tutorial_steps s ON s.tutorial_id = t.id
		GROUP BY t.id ORDER BY t.position, t.title`)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not load tutorials")
		return
	}
	defer rows.Close()

	list := []tutorialSummary{}
	for rows.Next() {
		var t tutorialSummary
		if err := rows.Scan(&t.Slug, &t.Title, &t.Summary, &t.Category, &t.StepCount, &t.Variables); err != nil {
			writeError(w, http.StatusInternalServerError, "could not load tutorials")
			return
		}
		list = append(list, t)
	}
	if rows.Err() != nil {
		writeError(w, http.StatusInternalServerError, "could not load tutorials")
		return
	}
	writeJSON(w, http.StatusOK, list)
}

// GetTutorial returns one tutorial with all its steps.
func (a *API) GetTutorial(w http.ResponseWriter, r *http.Request) {
	slug := chi.URLParam(r, "slug")

	var id int
	var t tutorialDetail
	err := a.DB.QueryRow(r.Context(),
		`SELECT id, slug, title, summary, category, variables FROM tutorials WHERE slug = $1`, slug).
		Scan(&id, &t.Slug, &t.Title, &t.Summary, &t.Category, &t.Variables)
	if errors.Is(err, pgx.ErrNoRows) {
		writeError(w, http.StatusNotFound, "tutorial not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not load tutorial")
		return
	}

	rows, err := a.DB.Query(r.Context(),
		`SELECT position, title, body_md FROM tutorial_steps WHERE tutorial_id = $1 ORDER BY position`, id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not load tutorial")
		return
	}
	defer rows.Close()

	t.Steps = []stepResponse{}
	for rows.Next() {
		var s stepResponse
		if err := rows.Scan(&s.Position, &s.Title, &s.BodyMD); err != nil {
			writeError(w, http.StatusInternalServerError, "could not load tutorial")
			return
		}
		t.Steps = append(t.Steps, s)
	}
	t.StepCount = len(t.Steps)
	writeJSON(w, http.StatusOK, t)
}
