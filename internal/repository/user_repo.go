package repository

import (
	"context"
	"fmt"
	"strings"
	"time"

	"xorm.io/xorm"

	"github.com/zuiwuchang/wordscard/internal/model"
)

type UserRepository interface {
	Create(ctx context.Context, user *model.User) error
	GetByID(ctx context.Context, id int64) (*model.User, error)
	GetByEmail(ctx context.Context, email string) (*model.User, error)
	UpdateLastLogin(ctx context.Context, id int64, loggedInAt time.Time) error
	UpdateStatus(ctx context.Context, id int64, status model.UserStatus) error
	UpdatePasswordHash(ctx context.Context, id int64, passwordHash string) error
	SoftDelete(ctx context.Context, id int64) error
}

type xormUserRepository struct {
	engine *xorm.Engine
}

func NewXormUserRepository(engine *xorm.Engine) UserRepository {
	return &xormUserRepository{engine: engine}
}

func (r *xormUserRepository) Create(ctx context.Context, user *model.User) error {
	user.Email = strings.TrimSpace(strings.ToLower(user.Email))

	affected, err := r.engine.Context(ctx).Insert(user)
	if err != nil {
		if isDuplicateKeyError(err) {
			return fmt.Errorf("%w: %v", ErrAlreadyExists, err)
		}
		return fmt.Errorf("insert user: %w", err)
	}
	if affected == 0 {
		return fmt.Errorf("insert user: no rows affected")
	}
	return nil
}

func (r *xormUserRepository) GetByID(ctx context.Context, id int64) (*model.User, error) {
	var user model.User
	has, err := r.engine.Context(ctx).ID(id).Get(&user)
	if err != nil {
		return nil, fmt.Errorf("get user by id: %w", err)
	}
	if !has {
		return nil, ErrNotFound
	}
	return &user, nil
}

func (r *xormUserRepository) GetByEmail(ctx context.Context, email string) (*model.User, error) {
	normalized := strings.TrimSpace(strings.ToLower(email))

	var user model.User
	has, err := r.engine.Context(ctx).Where("email = ?", normalized).Get(&user)
	if err != nil {
		return nil, fmt.Errorf("get user by email: %w", err)
	}
	if !has {
		return nil, ErrNotFound
	}
	return &user, nil
}

func (r *xormUserRepository) UpdateLastLogin(ctx context.Context, id int64, loggedInAt time.Time) error {
	user := &model.User{
		LastLoginAt: &loggedInAt,
	}
	affected, err := r.engine.Context(ctx).
		ID(id).
		Cols("last_login_at").
		Update(user)
	if err != nil {
		return fmt.Errorf("update last login: %w", err)
	}
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *xormUserRepository) UpdateStatus(ctx context.Context, id int64, status model.UserStatus) error {
	user := &model.User{
		Status: status,
	}
	affected, err := r.engine.Context(ctx).
		ID(id).
		Cols("status").
		Update(user)
	if err != nil {
		return fmt.Errorf("update user status: %w", err)
	}
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *xormUserRepository) UpdatePasswordHash(ctx context.Context, id int64, passwordHash string) error {
	user := &model.User{
		PasswordHash: passwordHash,
	}
	affected, err := r.engine.Context(ctx).
		ID(id).
		Cols("password_hash").
		Update(user)
	if err != nil {
		return fmt.Errorf("update password hash: %w", err)
	}
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *xormUserRepository) SoftDelete(ctx context.Context, id int64) error {
	affected, err := r.engine.Context(ctx).ID(id).Delete(new(model.User))
	if err != nil {
		return fmt.Errorf("soft delete user: %w", err)
	}
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

func isDuplicateKeyError(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "duplicate entry") ||
		strings.Contains(msg, "unique constraint") ||
		strings.Contains(msg, "unique failed")
}
