package api

import "net/http"

func (s *Server) healthCheckHandler(w http.ResponseWriter, r *http.Request) {
	if err := jsonResponse(w, http.StatusOK, map[string]string{"status": "ok"}); err != nil {
		s.internalServerError(w, r, err)
	}
}
