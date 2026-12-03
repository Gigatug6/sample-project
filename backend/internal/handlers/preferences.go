package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"tutorialsite/internal/middleware"
	"tutorialsite/internal/tutorials"
)

const maxPreferencesPerRequest = 100

type preferencesBody struct {
	Values map[string]string `json:"values"`
}

// GetPreferences returns the saved overrides of the current user as {key: value}.
func (a *API) GetPreferences(w http.ResponseWriter, r *http.Request) {
	userID, _ := middleware.UserID(r.Context())

	rows, err := a.DB.Query(r.Context(), `SELECT key, value FROM user_preferences WHERE user_id = $1`, userID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not load preferences")
		return
	}
	defer rows.Close()

	values := map[string]string{}
	for rows.Next() {
		var k, v string
		if err := rows.Scan(&k, &v); err != nil {
			writeError(w, http.StatusInternalServerError, "could not load preferences")
			return
		}
		values[k] = v
	}
	if rows.Err() != nil {
		writeError(w, http.StatusInternalServerError, "could not load preferences")
		return
	}
	writeJSON(w, http.StatusOK, values)
}

// PutPreferences merges the given {key: value} pairs into the user's preferences.
// Every key must be a variable declared by some tutorial and every value must
// match the pattern of that variable's type; otherwise nothing is saved.
func (a *API) PutPreferences(w http.ResponseWriter, r *http.Request) {
	userID, _ := middleware.UserID(r.Context())

	var body preferencesBody
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || len(body.Values) == 0 {
		writeError(w, http.StatusBadRequest, `expected a JSON body like {"values": {"key": "value"}}`)
		return
	}
	if len(body.Values) > maxPreferencesPerRequest {
		writeError(w, http.StatusBadRequest, "too many preferences in one request")
		return
	}

	types, err := a.variableTypes(r.Context(), body.Values)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not save preferences")
		return
	}
	for key, value := range body.Values {
		typ, known := types[key]
		if !known {
			writeError(w, http.StatusBadRequest, "unknown preference: "+key)
			return
		}
		if !tutorials.ValidValue(typ, value) {
			writeError(w, http.StatusBadRequest, "invalid value for "+key)
			return
		}
	}

	tx, err := a.DB.Begin(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not save preferences")
		return
	}
	defer tx.Rollback(r.Context()) //nolint:errcheck // no-op after commit

	for key, value := range body.Values {
		if _, err := tx.Exec(r.Context(), `
			INSERT INTO user_preferences (user_id, key, value) VALUES ($1, $2, $3)
			ON CONFLICT (user_id, key) DO UPDATE SET value = EXCLUDED.value, updated_at = now()`,
			userID, key, value); err != nil {
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) && pgErr.Code == "23503" { // user no longer exists
				a.Auth.ClearCookie(w)
				writeError(w, http.StatusUnauthorized, "authentication required")
				return
			}
			writeError(w, http.StatusInternalServerError, "could not save preferences")
			return
		}
	}
	if err := tx.Commit(r.Context()); err != nil {
		writeError(w, http.StatusInternalServerError, "could not save preferences")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// DeletePreference removes one override, so the default applies again.
func (a *API) DeletePreference(w http.ResponseWriter, r *http.Request) {
	userID, _ := middleware.UserID(r.Context())
	if _, err := a.DB.Exec(r.Context(),
		`DELETE FROM user_preferences WHERE user_id = $1 AND key = $2`, userID, chi.URLParam(r, "key")); err != nil {
		writeError(w, http.StatusInternalServerError, "could not reset preference")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// DeleteAllPreferences removes every override of the current user.
func (a *API) DeleteAllPreferences(w http.ResponseWriter, r *http.Request) {
	userID, _ := middleware.UserID(r.Context())
	if _, err := a.DB.Exec(r.Context(), `DELETE FROM user_preferences WHERE user_id = $1`, userID); err != nil {
		writeError(w, http.StatusInternalServerError, "could not reset preferences")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// variableTypes maps each requested key to the type declared in the tutorials
// (the first declaration wins when several tutorials share a key).
func (a *API) variableTypes(ctx context.Context, values map[string]string) (map[string]string, error) {
	keys := make([]string, 0, len(values))
	for k := range values {
		keys = append(keys, k)
	}
	rows, err := a.DB.Query(ctx, `
		SELECT DISTINCT ON (v->>'key') v->>'key', v->>'type'
		FROM tutorials t, jsonb_array_elements(t.variables) AS v
		WHERE v->>'key' = ANY($1)
		ORDER BY v->>'key', t.position, t.id`, keys)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	types := map[string]string{}
	for rows.Next() {
		var k, typ string
		if err := rows.Scan(&k, &typ); err != nil {
			return nil, err
		}
		types[k] = typ
	}
	return types, rows.Err()
}
