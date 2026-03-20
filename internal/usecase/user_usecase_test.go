package usecase_test

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"github.com/anuryadi/notification-service/internal/domain"
	"github.com/anuryadi/notification-service/internal/usecase"
	apperrors "github.com/anuryadi/notification-service/pkg/errors"
)

// Manual mock for demonstration
// Use `make mocks` to generate mocks automatically

type mockUserRepository struct {
	createFunc     func(ctx context.Context, user *domain.User) error
	getByEmailFunc func(ctx context.Context, email string) (*domain.User, error)
	getByIDFunc    func(ctx context.Context, id int64) (*domain.User, error)
	getListFunc    func(ctx context.Context, limit, offset int) ([]domain.User, int64, error)
}

func (m *mockUserRepository) Create(ctx context.Context, user *domain.User) error {
	return m.createFunc(ctx, user)
}

func (m *mockUserRepository) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	return m.getByEmailFunc(ctx, email)
}

func (m *mockUserRepository) GetByID(ctx context.Context, id int64) (*domain.User, error) {
	return m.getByIDFunc(ctx, id)
}

func (m *mockUserRepository) GetList(ctx context.Context, limit, offset int) ([]domain.User, int64, error) {
	return m.getListFunc(ctx, limit, offset)
}

func TestCreateUser_Success(t *testing.T) {
	mockRepo := &mockUserRepository{
		getByEmailFunc: func(ctx context.Context, email string) (*domain.User, error) {
			return nil, sql.ErrNoRows
		},
		createFunc: func(ctx context.Context, user *domain.User) error {
			user.ID = 1
			return nil
		},
	}

	uc := usecase.NewUserUsecase(mockRepo)
	user := &domain.User{
		Name:  "Test User",
		Email: "test@example.com",
	}

	err := uc.CreateUser(context.Background(), user)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if user.ID != 1 {
		t.Errorf("Expected user ID to be 1, got %d", user.ID)
	}
}

func TestCreateUser_DuplicateEmail(t *testing.T) {
	mockRepo := &mockUserRepository{
		getByEmailFunc: func(ctx context.Context, email string) (*domain.User, error) {
			return &domain.User{ID: 1, Email: email}, nil
		},
	}

	uc := usecase.NewUserUsecase(mockRepo)
	user := &domain.User{
		Name:  "Test User",
		Email: "test@example.com",
	}

	err := uc.CreateUser(context.Background(), user)

	var appErr *apperrors.AppError
	if !errors.As(err, &appErr) {
		t.Errorf("Expected AppError, got %T", err)
	}

	if appErr.StatusCode != 409 {
		t.Errorf("Expected status code 409, got %d", appErr.StatusCode)
	}
}

func TestGetUserByID_Success(t *testing.T) {
	expectedUser := &domain.User{
		ID:    1,
		Name:  "Test User",
		Email: "test@example.com",
	}

	mockRepo := &mockUserRepository{
		getByIDFunc: func(ctx context.Context, id int64) (*domain.User, error) {
			return expectedUser, nil
		},
	}

	uc := usecase.NewUserUsecase(mockRepo)
	user, err := uc.GetUserByID(context.Background(), 1)

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if user.ID != expectedUser.ID {
		t.Errorf("Expected user ID %d, got %d", expectedUser.ID, user.ID)
	}
}

func TestGetUserByID_NotFound(t *testing.T) {
	mockRepo := &mockUserRepository{
		getByIDFunc: func(ctx context.Context, id int64) (*domain.User, error) {
			return nil, sql.ErrNoRows
		},
	}

	uc := usecase.NewUserUsecase(mockRepo)
	_, err := uc.GetUserByID(context.Background(), 999)

	var appErr *apperrors.AppError
	if !errors.As(err, &appErr) {
		t.Errorf("Expected AppError, got %T", err)
	}

	if appErr.StatusCode != 404 {
		t.Errorf("Expected status code 404, got %d", appErr.StatusCode)
	}
}

// Example using generated mocks (after running `make mocks`)
/*
func TestCreateUser_WithGeneratedMock(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := mocks.NewMockUserRepository(ctrl)

	// Setup expectations
	mockRepo.EXPECT().
		GetByEmail(gomock.Any(), "test@example.com").
		Return(nil, sql.ErrNoRows)

	mockRepo.EXPECT().
		Create(gomock.Any(), gomock.Any()).
		DoAndReturn(func(ctx context.Context, user *domain.User) error {
			user.ID = 1
			return nil
		})

	uc := usecase.NewUserUsecase(mockRepo)
	user := &domain.User{
		Name:  "Test User",
		Email: "test@example.com",
	}

	err := uc.CreateUser(context.Background(), user)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
}
*/
