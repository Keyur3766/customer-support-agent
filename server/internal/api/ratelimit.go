package api

import (
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/httprate"
)

// clientIPKey rate-limits by the client IP that Routes() resolves via
// middleware.ClientIPFromRemoteAddr. If this server ends up behind a reverse
// proxy, load balancer, or CDN, swap that middleware for one of chi's other
// ClientIPFrom* variants (and configure the trusted proxy set) — otherwise
// every client resolves to the proxy's address and collapses into one bucket.
func clientIPKey(r *http.Request) (string, error) {
	return httprate.CanonicalizeIP(middleware.GetClientIP(r.Context())), nil
}

// userIDRateLimitKey rate-limits by the authenticated user ID. It must run
// after AuthTokenMiddleware — used only on routes already inside that group.
func userIDRateLimitKey(r *http.Request) (string, error) {
	userID, ok := userIDFromContext(r.Context())
	if !ok {
		return "", nil
	}

	return strconv.FormatInt(userID, 10), nil
}

func rateLimitExceededResponse(w http.ResponseWriter, r *http.Request) {
	writeJSONError(w, http.StatusTooManyRequests, "rate limit exceeded, please slow down and try again shortly")
}

// globalRateLimiter caps total requests per client IP across every route —
// a coarse backstop against generic abuse and brute forcing.
func (s *Server) globalRateLimiter() func(http.Handler) http.Handler {
	return httprate.LimitBy(s.config.RateLimit.GlobalPerMinute, time.Minute, clientIPKey,
		httprate.WithLimitHandler(rateLimitExceededResponse))
}

// guestRateLimiter caps POST /guest per IP. Guests are free JWTs minted with
// no credential, so without this a script can mint unlimited accounts to
// route around every per-user limit below.
func (s *Server) guestRateLimiter() func(http.Handler) http.Handler {
	return httprate.LimitBy(s.config.RateLimit.GuestSignupsPerHour, time.Hour, clientIPKey,
		httprate.WithLimitHandler(rateLimitExceededResponse))
}

// askRateLimiter caps POST /ask per authenticated user, both per minute and
// per day — each call makes one embedding request plus one LLM request.
func (s *Server) askRateLimiter() func(http.Handler) http.Handler {
	perMinute := httprate.LimitBy(s.config.RateLimit.AskPerMinute, time.Minute, userIDRateLimitKey,
		httprate.WithLimitHandler(rateLimitExceededResponse))
	perDay := httprate.LimitBy(s.config.RateLimit.AskPerDay, 24*time.Hour, userIDRateLimitKey,
		httprate.WithLimitHandler(rateLimitExceededResponse))

	return func(next http.Handler) http.Handler {
		return perMinute(perDay(next))
	}
}

// embeddingsRateLimiter caps POST /documents/{id}/embeddings per user. Cost
// scales with document size, so this stays deliberately tighter than Ask.
func (s *Server) embeddingsRateLimiter() func(http.Handler) http.Handler {
	return httprate.LimitBy(s.config.RateLimit.EmbeddingsPerHour, time.Hour, userIDRateLimitKey,
		httprate.WithLimitHandler(rateLimitExceededResponse))
}
