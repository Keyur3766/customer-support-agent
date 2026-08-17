package api

import (
	"errors"
	"log"
	"net/http"
	"strings"

	"github.com/Keyur3766/customer-support-agent/internal/service"
)

func (s *Server) internalServerError(w http.ResponseWriter, r *http.Request, err error) {
	log.Printf("internal server error: %s path: %s error: %s", r.Method, r.URL.Path, err)

	writeJSONError(w, http.StatusInternalServerError, "the server encountered a problem")
}

func (s *Server) badRequestResponse(w http.ResponseWriter, r *http.Request, err error) {
	log.Printf("bad request: %s path: %s error: %s", r.Method, r.URL.Path, err)

	writeJSONError(w, http.StatusBadRequest, err.Error())
}

func (s *Server) unauthorizedResponse(w http.ResponseWriter, r *http.Request, message string) {
	log.Printf("unauthorized: %s path: %s reason: %s", r.Method, r.URL.Path, message)

	writeJSONError(w, http.StatusUnauthorized, message)
}

func (s *Server) notFoundResponse(w http.ResponseWriter, r *http.Request, err error) {
	log.Printf("not found: %s path: %s error: %s", r.Method, r.URL.Path, err)

	writeJSONError(w, http.StatusNotFound, "not found")
}

// handleServiceError translates a service-layer error into the matching HTTP
// status. Keeping the mapping in one place stops each handler from inventing
// its own, and anything unrecognised stays a 500 so internals never leak.
func (s *Server) handleServiceError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, service.ErrValidation), errors.Is(err, service.ErrEmptyDocument):
		s.badRequestResponse(w, r, cleanValidationError(err))
	case errors.Is(err, service.ErrDocumentNotFound):
		writeJSONError(w, http.StatusNotFound, err.Error())
	case errors.Is(err, service.ErrEmailTaken), errors.Is(err, service.ErrCollectionExists):
		writeJSONError(w, http.StatusConflict, err.Error())
	case errors.Is(err, service.ErrInvalidCredentials), errors.Is(err, service.ErrInvalidToken):
		s.unauthorizedResponse(w, r, err.Error())
	case errors.Is(err, service.ErrBudgetExceeded):
		writeJSONError(w, http.StatusTooManyRequests, err.Error())
	default:
		s.internalServerError(w, r, err)
	}
}

// cleanValidationError strips the "validation failed: " prefix so the client
// sees just the actionable message.
func cleanValidationError(err error) error {
	msg := strings.TrimPrefix(err.Error(), service.ErrValidation.Error()+": ")

	return errors.New(msg)
}
