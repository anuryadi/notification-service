package usecase

import (
	"context"
	"database/sql"
	"errors"

	"github.com/anuryadi/notification-service/internal/domain"
	apperrors "github.com/anuryadi/notification-service/pkg/errors"
)

type userUsecase struct {
	userRepo domain.UserRepository
}

func NewUserUsecase(userRepo domain.UserRepository) domain.UserUsecase {
	return &userUsecase{
		userRepo: userRepo,
	}
}

func (u *userUsecase) CreateUser(ctx context.Context, user *domain.User) error {
	// Check if email already exists
	existingUser, err := u.userRepo.GetByEmail(ctx, user.Email)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return apperrors.NewInternalServerError("Failed to check existing user")
	}

	if existingUser != nil {
		return apperrors.NewConflictError("Email already registered")
	}

	if err := u.userRepo.Create(ctx, user); err != nil {
		return apperrors.NewInternalServerError("Failed to create user")
	}

	return nil
}

func (u *userUsecase) GetUserList(ctx context.Context, page, limit int) ([]domain.User, *domain.Pagination, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}

	offset := (page - 1) * limit
	users, total, err := u.userRepo.GetList(ctx, limit, offset)
	if err != nil {
		return nil, nil, apperrors.NewInternalServerError("Failed to get user list")
	}

	pagination := domain.NewPagination(page, limit, total)
	return users, pagination, nil
}

func (u *userUsecase) GetUserByID(ctx context.Context, id int64) (*domain.User, error) {
	user, err := u.userRepo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, apperrors.NewNotFoundError("User not found")
		}
		return nil, apperrors.NewInternalServerError("Failed to get user")
	}

	return user, nil
}
