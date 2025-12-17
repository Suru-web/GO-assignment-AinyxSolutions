package repository

import (
	"context"

	db "github.com/Suru-web/go-user-api/db/sqlc"
)

// UserRepository defines all database operations related to users
type UserRepository interface {
	CreateUser(ctx context.Context, name string, dob string) (db.User, error)
	GetUserByID(ctx context.Context, id int32) (db.User, error)
	UpdateUser(ctx context.Context, id int32, name string, dob string) (db.User, error)
	DeleteUser(ctx context.Context, id int32) error
	ListUsers(ctx context.Context) ([]db.User, error)
}
