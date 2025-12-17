package service

import (
	"context"
	"errors"
	"time"

	"github.com/Suru-web/go-user-api/internal/repository"
	"github.com/jackc/pgx/v5/pgconn"
)
type userService struct {
	repo repository.UserRepository
}

// NewUserService creates a new service with injected repository
func NewUserService(repo repository.UserRepository) UserService {
	return &userService{
		repo: repo,
	}
}

// calculateAge computes age based on DOB and current date
func calculateAge(dob time.Time, now time.Time) int {
	age := now.Year() - dob.Year()

	if now.Month() < dob.Month() || (now.Month() == dob.Month() && now.Day() < dob.Day()) {
		age--
	}


	return age
}

// CreateUser creates a user and returns response with calculated age
func (s *userService) CreateUser(ctx context.Context, name string, dob string) (*UserResponse, error) {
	user, err := s.repo.CreateUser(ctx, name, dob)
	if err != nil {
		return nil, err
	}

	age := calculateAge(user.Dob.Time, time.Now())

	return &UserResponse{
		ID:   user.ID,
		Name: user.Name,
		Dob:  user.Dob.Time.Format("2006-01-02"),
		Age:  age,
	}, nil
}

// GetUserByID fetches a user and calculates age dynamically
func (s *userService) GetUserByID(ctx context.Context, id int32) (*UserResponse, error) {
	user, err := s.repo.GetUserByID(ctx, id)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			return nil, err
		}
		return nil, err
	}

	age := calculateAge(user.Dob.Time, time.Now())

	return &UserResponse{
		ID:   user.ID,
		Name: user.Name,
		Dob:  user.Dob.Time.Format("2006-01-02"),
		Age:  age,
	}, nil
}

// UpdateUser updates user details and recalculates age
func (s *userService) UpdateUser(ctx context.Context, id int32, name string, dob string) (*UserResponse, error) {
	user, err := s.repo.UpdateUser(ctx, id, name, dob)
	if err != nil {
		return nil, err
	}

	age := calculateAge(user.Dob.Time, time.Now())

	return &UserResponse{
		ID:   user.ID,
		Name: user.Name,
		Dob:  user.Dob.Time.Format("2006-01-02"),
		Age:  age,
	}, nil
}

// DeleteUser removes a user by ID
func (s *userService) DeleteUser(ctx context.Context, id int32) error {
	return s.repo.DeleteUser(ctx, id)
}

// ListUsers returns all users with dynamically calculated age
func (s *userService) ListUsers(ctx context.Context) ([]UserResponse, error) {
	users, err := s.repo.ListUsers(ctx)
	if err != nil {
		return nil, err
	}

	result := make([]UserResponse, 0, len(users))

	for _, user := range users {
		result = append(result, UserResponse{
			ID:   user.ID,
			Name: user.Name,
			Dob:  user.Dob.Time.Format("2006-01-02"),
			Age:  calculateAge(user.Dob.Time, time.Now()),
		})
	}

	return result, nil
}
