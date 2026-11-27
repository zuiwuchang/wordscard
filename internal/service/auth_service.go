package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/zuiwuchang/wordscard/internal/auth"
	"github.com/zuiwuchang/wordscard/internal/model"
	"github.com/zuiwuchang/wordscard/internal/repository"
)

var (
	ErrEmailAlreadyUsed  = errors.New("email already registered")
	ErrInvalidCredential = errors.New("invalid email or password")
	ErrUserInactive      = errors.New("user account is inactive")
)

type AuthService struct {
	users repository.UserRepository
}

func NewAuthService(users repository.UserRepository) *AuthService {
	return &AuthService{users: users}
}

type RegisterInput struct {
	Email    string
	Username string
	Password string
	Locale   string
}

func (s *AuthService) Register(ctx context.Context, in RegisterInput) (*model.User, error) {
	email := strings.TrimSpace(strings.ToLower(in.Email))
	username := strings.TrimSpace(in.Username)
	if email == "" || username == "" || in.Password == "" {
		return nil, fmt.Errorf("email, username and password are required")
	}

	if _, err := s.users.GetByEmail(ctx, email); err == nil {
		return nil, ErrEmailAlreadyUsed
	} else if !errors.Is(err, repository.ErrNotFound) {
		return nil, fmt.Errorf("check existing user: %w", err)
	}

	hash, err := auth.HashPassword(in.Password)
	if err != nil {
		return nil, err
	}

	locale := strings.TrimSpace(in.Locale)
	if locale == "" {
		locale = "zh-TW"
	}

	now := time.Now().UTC()
	user := &model.User{
		Email:        email,
		Username:     username,
		PasswordHash: hash,
		Role:         "user",
		Status:       model.UserStatusActive,
		Locale:       locale,
		LastLoginAt:  &now,
	}

	if err := s.users.Create(ctx, user); err != nil {
		if errors.Is(err, repository.ErrAlreadyExists) {
			return nil, ErrEmailAlreadyUsed
		}
		return nil, err
	}

	return user, nil
}

type LoginInput struct {
	Email    string
	Password string
}

func (s *AuthService) Login(ctx context.Context, in LoginInput) (*model.User, error) {
	email := strings.TrimSpace(strings.ToLower(in.Email))
	if email == "" || in.Password == "" {
		return nil, ErrInvalidCredential
	}

	user, err := s.users.GetByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrInvalidCredential
		}
		return nil, err
	}

	if !user.IsActive() {
		return nil, ErrUserInactive
	}

	if !auth.VerifyPassword(user.PasswordHash, in.Password) {
		return nil, ErrInvalidCredential
	}

	now := time.Now().UTC()
	_ = s.users.UpdateLastLogin(ctx, user.ID, now)
	user.LastLoginAt = &now

	return user, nil
}

func (s *AuthService) GetProfile(ctx context.Context, userID int64) (*model.User, error) {
	return s.users.GetByID(ctx, userID)
}
