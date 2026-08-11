package api

import "net/http"

type createCollectionPayload struct {
	Name string `json:"name"`
}

type askQuestionPayload struct {
	Question string `json:"question"`
}

// createCollectionHandler handles POST /v1/collections — creates the vector
// store collection that document embeddings are written to. The vector size is
// server-side configuration, so the client only names the collection.
func (s *Server) createCollectionHandler(w http.ResponseWriter, r *http.Request) {
	var payload createCollectionPayload
	if err := readJSON(w, r, &payload); err != nil {
		s.badRequestResponse(w, r, err)
		return
	}

	collection, err := s.collections.CreateCollection(r.Context(), payload.Name)
	if err != nil {
		s.handleServiceError(w, r, err)
		return
	}

	if err := jsonResponse(w, http.StatusCreated, collection); err != nil {
		s.internalServerError(w, r, err)
	}
}
