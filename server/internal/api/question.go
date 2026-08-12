package api

import "net/http"

func (s *Server) askQuestionHandler(w http.ResponseWriter, r *http.Request) {
	var payload askQuestionPayload

	if err := readJSON(w, r, &payload); err != nil {
		s.badRequestResponse(w, r, err)
		return
	}

	answer, err := s.questions.AskQuestion(r.Context(), "keyurTest", payload.Question)

	if err != nil {
		s.handleServiceError(w, r, err)
		return
	}

	if err := jsonResponse(w, http.StatusCreated, answer); err != nil {
		s.internalServerError(w, r, err)
	}
}
