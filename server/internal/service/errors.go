package service

import "errors"

var (
	// ErrValidation wraps any caller-supplied input that failed validation.
	// The API layer maps it to 400.
	ErrValidation = errors.New("validation failed")

	ErrEmailTaken         = errors.New("a user with that email already exists")
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrInvalidToken       = errors.New("invalid or expired token")
	ErrEmptyDocument      = errors.New("no readable text found in the document")
	ErrDocumentNotFound   = errors.New("document not found")
	ErrCollectionExists   = errors.New("a collection with that name already exists")
	// ErrBudgetExceeded means the OpenAI spend ceiling has been reached — see
	// internal/embedding.SpendBudget. The API layer maps it to 429.
	ErrBudgetExceeded = errors.New("the OpenAI usage budget for this deployment has been reached, please try again later")
)
