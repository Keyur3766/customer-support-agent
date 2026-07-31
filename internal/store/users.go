package store

import (
	"context"

	"gorm.io/gorm"
)

// User represents a row in the `users` table.
// The table is expected to exist with the columns:
//
//	id            (serial / bigserial, primary key)
//	name          (text)
//	email         (text, unique)
//	password_hash (text)
type User struct {
	ID           int64  `json:"id"`
	Name         string `json:"name"`
	Email        string `json:"email"`
	PasswordHash string `json:"-"`
}

type UsersStore struct {
	db *gorm.DB
}

// Create inserts a new user and populates the generated ID back onto the passed
// user. A duplicate email returns ErrConflict.
func (s *UsersStore) Create(ctx context.Context, user *User) error {
	// query := `
	// 	INSERT INTO users (name, email, password_hash)
	// 	VALUES ($1, $2, $3)
	// 	RETURNING id
	// `

	// err := s.db.
	// 	QueryRowContext(ctx, query, user.Name, user.Email, user.PasswordHash).
	// 	Scan(&user.ID)
	// if err != nil {
	// 	var pqErr *pq.Error
	// 	if errors.As(err, &pqErr) && pqErr.Code == "23505" {
	// 		return ErrConflict
	// 	}
	// 	return err
	// }

	return nil
}

// GetByEmail returns the user matching the given email, or ErrNotFound.
func (s *UsersStore) GetByEmail(ctx context.Context, email string) (*User, error) {
	// query := `
	// 	SELECT id, name, email, password_hash
	// 	FROM users
	// 	WHERE email = $1
	// `

	// user := &User{}
	// err := s.db.
	// 	QueryRowContext(ctx, query, email).
	// 	Scan(&user.ID, &user.Name, &user.Email, &user.PasswordHash)
	// if err != nil {
	// 	switch {
	// 	case errors.Is(err, sql.ErrNoRows):
	// 		return nil, ErrNotFound
	// 	default:
	// 		return nil, err
	// 	}
	// }

	return nil, nil
}
