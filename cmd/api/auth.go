package main

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/Keyur3766/customer-support-agent/internal/store"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type signupPayload struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type loginPayload struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// signupHandler handles POST /v1/signup — creates a user with a bcrypt-hashed
// password and returns the created user (without the hash).
func (app *application) signupHandler(w http.ResponseWriter, r *http.Request) {
	var payload signupPayload
	if err := readJSON(w, r, &payload); err != nil {
		app.badRequestResponse(w, r, err)
		return
	}

	if err := validateSignup(payload); err != nil {
		app.badRequestResponse(w, r, err)
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(payload.Password), bcrypt.DefaultCost)
	if err != nil {
		app.internalServerError(w, r, err)
		return
	}

	user := &store.User{
		Name:         strings.TrimSpace(payload.Name),
		Email:        strings.ToLower(strings.TrimSpace(payload.Email)),
		PasswordHash: string(hash),
	}

	if err := app.store.Users.Create(r.Context(), user); err != nil {
		switch {
		case errors.Is(err, store.ErrConflict):
			writeJSONError(w, http.StatusConflict, "a user with that email already exists")
		default:
			app.internalServerError(w, r, err)
		}
		return
	}

	if err := jsonResponse(w, http.StatusCreated, user); err != nil {
		app.internalServerError(w, r, err)
	}
}

// loginHandler handles POST /v1/login — verifies credentials and returns a
// signed JWT on success.
func (app *application) loginHandler(w http.ResponseWriter, r *http.Request) {
	var payload loginPayload
	if err := readJSON(w, r, &payload); err != nil {
		app.badRequestResponse(w, r, err)
		return
	}

	if payload.Email == "" || payload.Password == "" {
		app.badRequestResponse(w, r, errors.New("email and password are required"))
		return
	}

	email := strings.ToLower(strings.TrimSpace(payload.Email))

	user, err := app.store.Users.GetByEmail(r.Context(), email)
	if err != nil {
		switch {
		case errors.Is(err, store.ErrNotFound):
			// Don't reveal whether the email exists.
			writeJSONError(w, http.StatusUnauthorized, "invalid credentials")
		default:
			app.internalServerError(w, r, err)
		}
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(payload.Password)); err != nil {
		writeJSONError(w, http.StatusUnauthorized, "invalid credentials")
		return
	}

	token, err := app.generateToken(user)
	if err != nil {
		app.internalServerError(w, r, err)
		return
	}

	if err := jsonResponse(w, http.StatusOK, map[string]string{"token": token}); err != nil {
		app.internalServerError(w, r, err)
	}
}

// generateToken builds and signs an HS256 JWT for the given user.
func (app *application) generateToken(user *store.User) (string, error) {
	now := time.Now()
	claims := jwt.MapClaims{
		"sub": strconv.FormatInt(user.ID, 10),
		"iat": now.Unix(),
		"nbf": now.Unix(),
		"exp": now.Add(app.config.auth.exp).Unix(),
		"iss": app.config.auth.iss,
		"aud": app.config.auth.iss,
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(app.config.auth.secret))
}

func validateSignup(p signupPayload) error {
	if strings.TrimSpace(p.Name) == "" {
		return errors.New("name is required")
	}
	if strings.TrimSpace(p.Email) == "" || !strings.Contains(p.Email, "@") {
		return errors.New("a valid email is required")
	}
	if len(p.Password) < 8 {
		return errors.New("password must be at least 8 characters long")
	}
	return nil
}
