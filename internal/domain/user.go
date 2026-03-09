package domain

import (
	"context"
	"time"
)

type User struct {
	ID        int64     `json:"id" db:"id"`
	Name      string    `json:"name" db:"name"`
	Email     string    `json:"email" db:"email"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}

type UserRepository interface {
	Create(ctx context.Context, user *User) error
	GetList(ctx context.Context, limit, offset int) ([]User, int64, error)
	GetByID(ctx context.Context, id int64) (*User, error)
	GetByEmail(ctx context.Context, email string) (*User, error)
}

type UserUsecase interface {
	CreateUser(ctx context.Context, user *User) error
	GetUserList(ctx context.Context, page, limit int) ([]User, *Pagination, error)
	GetUserByID(ctx context.Context, id int64) (*User, error)
}
