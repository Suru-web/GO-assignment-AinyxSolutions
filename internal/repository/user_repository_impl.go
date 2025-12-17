package repository

import (
	"context"
	"time"

	db "github.com/Suru-web/go-user-api/db/sqlc"
	"github.com/jackc/pgx/v5/pgtype"
)

type userRepository struct {
	queries *db.Queries
}

func NewUserRepository(q *db.Queries) UserRepository {
	return &userRepository{
		queries: q,
	}
}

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

func (r *userRepository) GetUserByID(ctx context.Context, id int32) (db.User, error) {
	return r.queries.GetUserByID(ctx, id)
}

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


func (r *userRepository) DeleteUser(ctx context.Context, id int32) error {
	return r.queries.DeleteUser(ctx, id)
}

func (r *userRepository) ListUsers(ctx context.Context) ([]db.User, error) {
	return r.queries.ListUsers(ctx)
}
