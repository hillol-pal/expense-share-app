package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/hp/expense-share/internal/domain"
	"github.com/hp/expense-share/internal/domain/user"
	"github.com/hp/expense-share/internal/platform/id"
	"github.com/hp/expense-share/internal/ports"
)

type UserService struct {
	users ports.UserRepository
}

func NewUserService(users ports.UserRepository) *UserService {
	return &UserService{users: users}
}

func (s *UserService) Create(ctx context.Context, in user.CreateInput) (*user.User, error) {
	email := strings.TrimSpace(strings.ToLower(in.Email))
	name := strings.TrimSpace(in.DisplayName)
	if email == "" || name == "" {
		return nil, fmt.Errorf("%w: email and display_name are required", domain.ErrValidation)
	}

	now := time.Now().UTC()
	u := &user.User{
		ID:          id.New(),
		Email:       email,
		DisplayName: name,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if err := s.users.Create(ctx, u); err != nil {
		return nil, err
	}
	return u, nil
}

func (s *UserService) Get(ctx context.Context, userID string) (*user.User, error) {
	return s.users.GetByID(ctx, userID)
}
