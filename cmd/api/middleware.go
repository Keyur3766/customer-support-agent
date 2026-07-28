package main

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/golang-jwt/jwt/v5"
)

type contextKey string

const userIDKey contextKey = "userID"

// AuthTokenMiddleware validates the `Authorization: Bearer <token>` header,
// verifies the JWT signature/claims, and stores the authenticated user ID on
// the request context for downstream handlers.
func (app *application) AuthTokenMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			writeJSONError(w, http.StatusUnauthorized, "authorization header is missing")
			return
		}

		parts := strings.Fields(authHeader)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "bearer") {
			writeJSONError(w, http.StatusUnauthorized, "authorization header is malformed")
			return
		}

		token, err := app.validateToken(parts[1])
		if err != nil {
			writeJSONError(w, http.StatusUnauthorized, "invalid or expired token")
			return
		}

		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok || !token.Valid {
			writeJSONError(w, http.StatusUnauthorized, "invalid token claims")
			return
		}

		sub, err := claims.GetSubject()
		if err != nil {
			writeJSONError(w, http.StatusUnauthorized, "invalid token subject")
			return
		}

		userID, err := strconv.ParseInt(sub, 10, 64)
		if err != nil {
			writeJSONError(w, http.StatusUnauthorized, "invalid token subject")
			return
		}

		ctx := context.WithValue(r.Context(), userIDKey, userID)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// validateToken parses and verifies an HS256 JWT signed with the app secret.
func (app *application) validateToken(tokenString string) (*jwt.Token, error) {
	return jwt.Parse(
		tokenString,
		func(t *jwt.Token) (any, error) {
			if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
			}
			return []byte(app.config.auth.secret), nil
		},
		jwt.WithIssuer(app.config.auth.iss),
		jwt.WithAudience(app.config.auth.iss),
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
	)
}

// userIDFromContext returns the authenticated user ID set by
// AuthTokenMiddleware. The bool is false when the request was not authenticated.
func userIDFromContext(ctx context.Context) (int64, bool) {
	userID, ok := ctx.Value(userIDKey).(int64)
	return userID, ok
}
