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
)
