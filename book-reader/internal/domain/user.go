package domain

import "context"

type User struct {
	ID           string
	Username     string
	PasswordHash string
}

type UserRepository interface {
	Create(ctx context.Context, u *User) error
	GetByUsername(ctx context.Context, username string) (*User, error)
	GetByID(ctx context.Context, id string) (*User, error)
}
