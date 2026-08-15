package api

import (
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
)

// createEmbeddingsHandler handles POST /v1/documents/{documentID}/embeddings —
// chunks the stored document and embeds every chunk. This is the only path that
// reaches the embedding provider.
func (s *Server) createEmbeddingsHandler(w http.ResponseWriter, r *http.Request) {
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

	chunks, err := s.embeddings.CreateForDocument(r.Context(), userID, documentID)
	if err != nil {
		s.handleServiceError(w, r, err)
		return
	}

	s.collections.InsertVector(r.Context(), defaultCollectionName, chunks)

	if err := jsonResponse(w, http.StatusCreated, chunks); err != nil {
		s.internalServerError(w, r, err)
	}
}
