package api

import (
	"errors"
	"log"
	"net/http"
)

const maxUploadSize = 20 << 20 // 20mb

// uploadDocumentHandler handles POST /v1/documents — stores the file's text and
// returns its ID. No chunking or embedding happens here; call
// POST /v1/documents/{documentID}/embeddings for that.
func (s *Server) uploadDocumentHandler(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(r.Context())
	log.Println(userID)
	if !ok {
		s.unauthorizedResponse(w, r, "unauthorized")
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxUploadSize)

	if err := r.ParseMultipartForm(maxUploadSize); err != nil {
		s.badRequestResponse(w, r, errors.New("could not read the uploaded file"))
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		s.badRequestResponse(w, r, errors.New("a file is required in the `file` form field"))
		return
	}
	defer file.Close()

	doc, err := s.documents.Upload(r.Context(), userID, header.Filename, file, header.Size)
	if err != nil {
		s.handleServiceError(w, r, err)
		return
	}

	if err := jsonResponse(w, http.StatusCreated, doc); err != nil {
		s.internalServerError(w, r, err)
	}
}

// listDocumentsHandler handles GET /v1/documents — returns every document the
// caller has uploaded, most recent first.
func (s *Server) listDocumentsHandler(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(r.Context())

	if !ok {
		s.unauthorizedResponse(w, r, "unauthorized")
		return
	}

	docs, err := s.documents.ListByUser(r.Context(), userID)
	if err != nil {
		s.handleServiceError(w, r, err)
		return
	}

	if err := jsonResponse(w, http.StatusOK, docs); err != nil {
		s.internalServerError(w, r, err)
	}
}
