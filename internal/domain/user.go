package domain

import "context"

// User is a login identity.
type User struct {
	ID           int64  `db:"id" json:"id"`
	Email        string `db:"email" json:"email"`
	FullName     string `db:"full_name" json:"fullName"`
	PasswordHash string `db:"password_hash" json:"-"`
	Role         string `db:"role" json:"role"`
}

// UserRepository is the persistence port for users.
type UserRepository interface {
	GetByEmail(ctx context.Context, email string) (*User, error)
}
