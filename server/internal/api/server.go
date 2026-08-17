// Package api is the HTTP transport layer. Handlers here only decode requests,
// call a service and encode the result — no business logic, no third-party
// clients.
package api

import (
	"log"
	"net/http"
	"time"

	"github.com/Keyur3766/customer-support-agent/internal/config"
	"github.com/Keyur3766/customer-support-agent/internal/service"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
)

// defaultCollectionName is the single Qdrant collection every document's
// chunks are written to and searched from — chunks are scoped to a document
// via the document_id field on each point's payload, not by collection.
const defaultCollectionName = "Documents"

type Server struct {
	config      config.Config
	auth        *service.Auth
	documents   *service.Documents
	embeddings  *service.Embeddings
	collections *service.Collections
	questions   *service.QuestionContext
	messages    *service.Messages
}

func NewServer(cfg config.Config, auth *service.Auth, documents *service.Documents, embeddings *service.Embeddings, collections *service.Collections, question *service.QuestionContext, messages *service.Messages) *Server {
	return &Server{
		config:      cfg,
		auth:        auth,
		documents:   documents,
		embeddings:  embeddings,
		collections: collections,
		questions:   question,
		messages:    messages,
	}
}

func (s *Server) Routes() http.Handler {
	r := chi.NewRouter()

	r.Use(middleware.RequestID)
	r.Use(middleware.ClientIPFromRemoteAddr) // pick one ClientIPFrom* based on your infra, see below
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   s.config.CORS.AllowedOrigins,
		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Content-Type", "Authorization"},
		AllowCredentials: false,
		MaxAge:           300,
	}))

	// Set a timeout value on the request context (ctx), that will signal
	// through ctx.Done() that the request has timed out and further
	// processing should be stopped.
	r.Use(middleware.Timeout(60 * time.Second))

	// Coarse per-IP backstop against generic abuse, applied to every route.
	// The OpenAI-touching routes below layer tighter, per-user limits on top.
	r.Use(s.globalRateLimiter())

	r.Route("/v1", func(r chi.Router) {
		r.Get("/healthCheck", s.healthCheckHandler)

		r.Post("/signup", s.signupHandler)
		r.Post("/login", s.loginHandler)
		r.With(s.guestRateLimiter()).Post("/guest", s.guestHandler)
		r.Group(func(r chi.Router) {
			r.Use(s.AuthTokenMiddleware)

			r.Get("/me", s.getCurrentUserHandler)

			r.Post("/collections", s.createCollectionHandler)

			r.Route("/documents", func(r chi.Router) {
				r.Post("/", s.uploadDocumentHandler)
				r.Get("/", s.listDocumentsHandler)

				r.Route("/{documentID}", func(r chi.Router) {
					r.With(s.embeddingsRateLimiter()).Post("/embeddings", s.createEmbeddingsHandler)
					r.With(s.askRateLimiter()).Post("/ask", s.askQuestionHandler)
					r.Get("/messages", s.listMessagesHandler)
				})
			})
		})
	})

	return r
}

func (s *Server) Run() error {
	srv := &http.Server{
		Addr:         s.config.Addr,
		Handler:      s.Routes(),
		WriteTimeout: time.Second * 30,
		ReadTimeout:  time.Second * 10,
		IdleTimeout:  time.Minute,
	}

	log.Printf("server has started on %s", s.config.Addr)

	return srv.ListenAndServe()
}
