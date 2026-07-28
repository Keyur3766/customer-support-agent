package main

import "net/http"

// getCurrentUserHandler handles GET /v1/me — a sample protected endpoint that
// returns the authenticated user ID resolved from the JWT by AuthTokenMiddleware.
func (app *application) getCurrentUserHandler(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(r.Context())
	if !ok {
		writeJSONError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	if err := jsonResponse(w, http.StatusOK, map[string]int64{"user_id": userID}); err != nil {
		app.internalServerError(w, r, err)
	}
}
