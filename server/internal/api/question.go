package api

import (
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
)

// askQuestionHandler handles POST /v1/documents/{documentID}/ask — answers a
// question against that document's chunks and records the exchange in its
// conversation history.
func (s *Server) askQuestionHandler(w http.ResponseWriter, r *http.Request) {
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

	var payload askQuestionPayload
	if err := readJSON(w, r, &payload); err != nil {
		s.badRequestResponse(w, r, err)
		return
	}

	answer, err := s.questions.AskQuestion(r.Context(), defaultCollectionName, userID, documentID, payload.Question)
	if err != nil {
		s.handleServiceError(w, r, err)
		return
	}

	if err := jsonResponse(w, http.StatusCreated, answer); err != nil {
		s.internalServerError(w, r, err)
	}
}
