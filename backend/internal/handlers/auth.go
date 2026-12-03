package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/mail"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"tutorialsite/internal/auth"
	"tutorialsite/internal/middleware"
)

const (
	minPasswordLen = 8
	maxPasswordLen = 72 // bcrypt ignores everything after 72 bytes
)

type credentials struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type userResponse struct {
	ID        string    `json:"id"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"createdAt"`
}

// dummyHash is compared against when the email is unknown, so that login
// timing does not reveal which emails are registered.
var dummyHash, _ = auth.HashPassword("dummy-password-for-timing")

func decodeCredentials(r *http.Request) (credentials, error) {
	var c credentials
	if err := json.NewDecoder(r.Body).Decode(&c); err != nil {
		return c, errors.New("invalid JSON body")
	}
	c.Email = strings.ToLower(strings.TrimSpace(c.Email))
	return c, nil
}

// Register creates an account and logs the user in.
func (a *API) Register(w http.ResponseWriter, r *http.Request) {
	c, err := decodeCredentials(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if _, err := mail.ParseAddress(c.Email); err != nil || len(c.Email) > 254 {
		writeError(w, http.StatusBadRequest, "invalid email address")
		return
	}
	if len(c.Password) < minPasswordLen || len(c.Password) > maxPasswordLen {
		writeError(w, http.StatusBadRequest, "password must be between 8 and 72 characters")
		return
	}

	hash, err := auth.HashPassword(c.Password)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not create account")
		return
	}

	var u userResponse
	err = a.DB.QueryRow(r.Context(),
		`INSERT INTO users (email, password_hash) VALUES ($1, $2) RETURNING id, email, created_at`,
		c.Email, hash).Scan(&u.ID, &u.Email, &u.CreatedAt)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			writeError(w, http.StatusConflict, "this email is already registered")
			return
		}
		writeError(w, http.StatusInternalServerError, "could not create account")
		return
	}

	a.startSession(w, u.ID)
	writeJSON(w, http.StatusCreated, u)
}

// Login verifies credentials and sets the session cookie.
func (a *API) Login(w http.ResponseWriter, r *http.Request) {
	c, err := decodeCredentials(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	var u userResponse
	var hash string
	err = a.DB.QueryRow(r.Context(),
		`SELECT id, email, created_at, password_hash FROM users WHERE email = $1`, c.Email).
		Scan(&u.ID, &u.Email, &u.CreatedAt, &hash)
	if errors.Is(err, pgx.ErrNoRows) {
		auth.CheckPassword(dummyHash, c.Password)
		writeError(w, http.StatusUnauthorized, "invalid email or password")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "login failed")
		return
	}
	if !auth.CheckPassword(hash, c.Password) {
		writeError(w, http.StatusUnauthorized, "invalid email or password")
		return
	}

	a.startSession(w, u.ID)
	writeJSON(w, http.StatusOK, u)
}

// Logout clears the session cookie.
func (a *API) Logout(w http.ResponseWriter, _ *http.Request) {
	a.Auth.ClearCookie(w)
	w.WriteHeader(http.StatusNoContent)
}

// Me returns the currently authenticated user.
func (a *API) Me(w http.ResponseWriter, r *http.Request) {
	id, _ := middleware.UserID(r.Context())
	var u userResponse
	err := a.DB.QueryRow(r.Context(),
		`SELECT id, email, created_at FROM users WHERE id = $1`, id).
		Scan(&u.ID, &u.Email, &u.CreatedAt)
	if err != nil {
		// Token was valid but the user no longer exists.
		a.Auth.ClearCookie(w)
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	writeJSON(w, http.StatusOK, u)
}

func (a *API) startSession(w http.ResponseWriter, userID string) {
	token, err := a.Auth.Issue(userID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not create session")
		return
	}
	a.Auth.SetCookie(w, token)
}
