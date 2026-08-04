package api

import (
	"context"
	"net/http"
	"strings"
)

type contextKey string

const userIDKey contextKey = "userID"

// AuthTokenMiddleware validates the `Authorization: Bearer <token>` header and
// stores the authenticated user ID on the request context for downstream
// handlers. Verifying the token itself is the auth service's job.
func (s *Server) AuthTokenMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			s.unauthorizedResponse(w, r, "authorization header is missing")
			return
		}

		parts := strings.Fields(authHeader)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "bearer") {
			s.unauthorizedResponse(w, r, "authorization header is malformed")
			return
		}

		userID, err := s.auth.AuthenticateToken(parts[1])
		if err != nil {
			s.unauthorizedResponse(w, r, "invalid or expired token")
			return
		}

		ctx := context.WithValue(r.Context(), userIDKey, userID)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// userIDFromContext returns the authenticated user ID set by
// AuthTokenMiddleware. The bool is false when the request was not authenticated.
func userIDFromContext(ctx context.Context) (int64, bool) {
	userID, ok := ctx.Value(userIDKey).(int64)
	return userID, ok
}
