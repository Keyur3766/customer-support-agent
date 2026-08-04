package api

import "net/http"

// getCurrentUserHandler handles GET /v1/me — a sample protected endpoint that
// returns the authenticated user ID resolved from the JWT by AuthTokenMiddleware.
func (s *Server) getCurrentUserHandler(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(r.Context())
	if !ok {
		s.unauthorizedResponse(w, r, "unauthorized")
		return
	}

	if err := jsonResponse(w, http.StatusOK, map[string]int64{"user_id": userID}); err != nil {
		s.internalServerError(w, r, err)
	}
}
