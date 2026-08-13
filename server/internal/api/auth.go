package api

import (
	"net/http"

	"github.com/Keyur3766/customer-support-agent/internal/service"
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

// signupHandler handles POST /v1/signup — creates a user and returns it
// (without the password hash).
func (s *Server) signupHandler(w http.ResponseWriter, r *http.Request) {
	var payload signupPayload
	if err := readJSON(w, r, &payload); err != nil {
		s.badRequestResponse(w, r, err)
		return
	}

	user, err := s.auth.Signup(r.Context(), service.SignupInput{
		Name:     payload.Name,
		Email:    payload.Email,
		Password: payload.Password,
	})
	if err != nil {
		s.handleServiceError(w, r, err)
		return
	}

	if err := jsonResponse(w, http.StatusCreated, user); err != nil {
		s.internalServerError(w, r, err)
	}
}

// guestHandler handles POST /v1/guest — creates a throwaway anonymous user
// and returns a signed JWT, letting a visitor use the product without
// registering.
func (s *Server) guestHandler(w http.ResponseWriter, r *http.Request) {
	token, err := s.auth.Guest(r.Context())
	if err != nil {
		s.handleServiceError(w, r, err)
		return
	}

	if err := jsonResponse(w, http.StatusOK, map[string]string{"token": token}); err != nil {
		s.internalServerError(w, r, err)
	}
}

// loginHandler handles POST /v1/login — verifies credentials and returns a
// signed JWT on success.
func (s *Server) loginHandler(w http.ResponseWriter, r *http.Request) {
	var payload loginPayload
	if err := readJSON(w, r, &payload); err != nil {
		s.badRequestResponse(w, r, err)
		return
	}

	token, err := s.auth.Login(r.Context(), payload.Email, payload.Password)
	if err != nil {
		s.handleServiceError(w, r, err)
		return
	}

	if err := jsonResponse(w, http.StatusOK, map[string]string{"token": token}); err != nil {
		s.internalServerError(w, r, err)
	}
}
