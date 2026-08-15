package api

import (
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
)

// listMessagesHandler handles GET /v1/documents/{documentID}/messages —
// returns a document's full conversation history, oldest first.
func (s *Server) listMessagesHandler(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(r.Context())
	if !ok {
		s.unauthorizedResponse(w, r, "unauthorized")
		return
	}

	documentID := chi.URLParam(r, "documentID")
	if documentID == "" {
		s.badRequestResponse(w, r, errors.New("a document id is required"))
		return
	}

	messages, err := s.messages.ListByDocument(r.Context(), userID, documentID)
	if err != nil {
		s.handleServiceError(w, r, err)
		return
	}

	if err := jsonResponse(w, http.StatusOK, messages); err != nil {
		s.internalServerError(w, r, err)
	}
}
