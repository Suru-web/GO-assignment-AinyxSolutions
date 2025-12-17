package service

import (
	"context"
)

// UserService defines business operations for user management
type UserService interface {
	CreateUser(ctx context.Context, name string, dob string) (*UserResponse, error)
	GetUserByID(ctx context.Context, id int32) (*UserResponse, error)
	UpdateUser(ctx context.Context, id int32, name string, dob string) (*UserResponse, error)
	DeleteUser(ctx context.Context, id int32) error
	ListUsers(ctx context.Context) ([]UserResponse, error)
}
