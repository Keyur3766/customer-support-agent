package api

import (
	"errors"
	"log"
	"net/http"
	"path/filepath"
	"strings"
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

	if !strings.EqualFold(filepath.Ext(header.Filename), ".pdf") {
		s.badRequestResponse(w, r, errors.New("only pdf files are supported"))
		return
	}

	doc, err := s.documents.Upload(r.Context(), userID, header.Filename, file, header.Size)
	if err != nil {
		s.handleServiceError(w, r, err)
		return
	}

	if err := jsonResponse(w, http.StatusCreated, doc); err != nil {
		s.internalServerError(w, r, err)
	}
}
