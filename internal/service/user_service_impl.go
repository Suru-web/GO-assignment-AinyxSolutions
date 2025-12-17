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

func NewUserService(repo repository.UserRepository) UserService {
	return &userService{
		repo: repo,
	}
}

func calculateAge(dob time.Time) int {
	now := time.Now()
	age := now.Year() - dob.Year()

	if now.YearDay() < dob.YearDay() {
		age--
	}

	return age
}

func (s *userService) CreateUser(ctx context.Context, name string, dob string) (*UserResponse, error) {
	user, err := s.repo.CreateUser(ctx, name, dob)
	if err != nil {
		return nil, err
	}

	age := calculateAge(user.Dob.Time)

	return &UserResponse{
		ID:   user.ID,
		Name: user.Name,
		Dob:  user.Dob.Time.Format("2006-01-02"),
		Age:  age,
	}, nil
}

func (s *userService) GetUserByID(ctx context.Context, id int32) (*UserResponse, error) {
	user, err := s.repo.GetUserByID(ctx, id)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			return nil, err
		}
		return nil, err
	}

	age := calculateAge(user.Dob.Time)

	return &UserResponse{
		ID:   user.ID,
		Name: user.Name,
		Dob:  user.Dob.Time.Format("2006-01-02"),
		Age:  age,
	}, nil
}

func (s *userService) UpdateUser(ctx context.Context, id int32, name string, dob string) (*UserResponse, error) {
	user, err := s.repo.UpdateUser(ctx, id, name, dob)
	if err != nil {
		return nil, err
	}

	age := calculateAge(user.Dob.Time)

	return &UserResponse{
		ID:   user.ID,
		Name: user.Name,
		Dob:  user.Dob.Time.Format("2006-01-02"),
		Age:  age,
	}, nil
}

func (s *userService) DeleteUser(ctx context.Context, id int32) error {
	return s.repo.DeleteUser(ctx, id)
}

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
			Age:  calculateAge(user.Dob.Time),
		})
	}

	return result, nil
}
