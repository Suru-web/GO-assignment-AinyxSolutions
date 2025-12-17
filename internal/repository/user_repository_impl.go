package repository

import (
	"context"
	"time"

	db "github.com/Suru-web/go-user-api/db/sqlc"
	"github.com/jackc/pgx/v5/pgtype"
)

// userRepository implements UserRepository using SQLC queries
type userRepository struct {
	queries *db.Queries
}

// NewUserRepository creates a new repository with SQLC queries
func NewUserRepository(q *db.Queries) UserRepository {
	return &userRepository{
		queries: q,
	}
}

// CreateUser inserts a new user after parsing DOB into pgtype.Date
func (r *userRepository) CreateUser(ctx context.Context, name string, dob string) (db.User, error) {
	parsedDOB, err := time.Parse("2006-01-02", dob)
	if err != nil {
		return db.User{}, err
	}

	return r.queries.CreateUser(ctx, db.CreateUserParams{
		Name: name,
		Dob: pgtype.Date{
			Time:  parsedDOB,
			Valid: true,
		},
	})
}

// GetUserByID fetches a single user by ID
func (r *userRepository) GetUserByID(ctx context.Context, id int32) (db.User, error) {
	return r.queries.GetUserByID(ctx, id)
}

// UpdateUser updates an existing user record by ID
func (r *userRepository) UpdateUser(ctx context.Context, id int32, name string, dob string) (db.User, error) {
	parsedDOB, err := time.Parse("2006-01-02", dob)
	if err != nil {
		return db.User{}, err
	}

	return r.queries.UpdateUser(ctx, db.UpdateUserParams{
		ID:   id,
		Name: name,
		Dob: pgtype.Date{
			Time:  parsedDOB,
			Valid: true,
		},
	})
}

// DeleteUser removes a user record by ID
func (r *userRepository) DeleteUser(ctx context.Context, id int32) error {
	return r.queries.DeleteUser(ctx, id)
}

// ListUsers returns all users from the database
func (r *userRepository) ListUsers(ctx context.Context) ([]db.User, error) {
	return r.queries.ListUsers(ctx)
}
