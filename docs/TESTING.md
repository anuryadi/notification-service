# Testing Guide

## Overview

Boilerplate ini menggunakan Go's built-in testing framework dengan mock generation untuk unit testing.

## Mock Generation

### Generate Mocks

```bash
# Generate all mocks
make mocks
```

Ini akan generate mocks untuk semua interfaces di `internal/domain/` ke folder `internal/mocks/`.

### Manual Mock Generation

```bash
# Install mockgen
go install go.uber.org/mock/mockgen@latest

# Generate mock for specific interface
mockgen -source=internal/domain/user.go \
    -destination=internal/mocks/mock_user_repository.go \
    -package=mocks \
    UserRepository
```

## Writing Tests

### Unit Test Structure

```go
package usecase_test

import (
    "context"
    "testing"
    
    "github.com/anuryadi/go-boilerplate/internal/domain"
    "github.com/anuryadi/go-boilerplate/internal/mocks"
    "github.com/anuryadi/go-boilerplate/internal/usecase"
    "go.uber.org/mock/gomock"
)

func TestCreateUser(t *testing.T) {
    // Setup
    ctrl := gomock.NewController(t)
    defer ctrl.Finish()
    
    mockRepo := mocks.NewMockUserRepository(ctrl)
    
    // Define expectations
    mockRepo.EXPECT().
        GetByEmail(gomock.Any(), "test@example.com").
        Return(nil, sql.ErrNoRows)
    
    mockRepo.EXPECT().
        Create(gomock.Any(), gomock.Any()).
        DoAndReturn(func(ctx context.Context, user *domain.User) error {
            user.ID = 1
            return nil
        })
    
    // Execute
    uc := usecase.NewUserUsecase(mockRepo)
    user := &domain.User{
        Name:  "Test User",
        Email: "test@example.com",
    }
    
    err := uc.CreateUser(context.Background(), user)
    
    // Assert
    if err != nil {
        t.Errorf("Expected no error, got %v", err)
    }
    
    if user.ID != 1 {
        t.Errorf("Expected user ID 1, got %d", user.ID)
    }
}
```

### Table-Driven Tests

```go
func TestValidateEmail(t *testing.T) {
    tests := []struct {
        name    string
        email   string
        wantErr bool
    }{
        {"valid email", "test@example.com", false},
        {"invalid email", "invalid", true},
        {"empty email", "", true},
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            err := ValidateEmail(tt.email)
            if (err != nil) != tt.wantErr {
                t.Errorf("ValidateEmail() error = %v, wantErr %v", err, tt.wantErr)
            }
        })
    }
}
```

## Running Tests

### Run All Tests

```bash
make test
```

### Run Specific Package

```bash
go test ./internal/usecase/...
```

### Run Specific Test

```bash
go test -run TestCreateUser ./internal/usecase/
```

### Run with Verbose Output

```bash
go test -v ./...
```

### Run with Coverage

```bash
go test -cover ./...
```

### Generate Coverage Report

```bash
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out -o coverage.html
```

## Mock Expectations

### Basic Expectations

```go
// Expect method to be called once
mockRepo.EXPECT().
    GetByID(gomock.Any(), int64(1)).
    Return(&user, nil)

// Expect method to be called multiple times
mockRepo.EXPECT().
    GetByID(gomock.Any(), gomock.Any()).
    Return(&user, nil).
    Times(3)

// Expect method to be called at least once
mockRepo.EXPECT().
    GetByID(gomock.Any(), gomock.Any()).
    Return(&user, nil).
    MinTimes(1)
```

### Argument Matchers

```go
// Any argument
mockRepo.EXPECT().
    Create(gomock.Any(), gomock.Any())

// Specific value
mockRepo.EXPECT().
    GetByID(gomock.Any(), int64(1))

// Custom matcher
mockRepo.EXPECT().
    Create(gomock.Any(), gomock.AssignableToTypeOf(&domain.User{}))
```

### Return Values

```go
// Return specific values
mockRepo.EXPECT().
    GetByID(gomock.Any(), int64(1)).
    Return(&user, nil)

// Return error
mockRepo.EXPECT().
    GetByID(gomock.Any(), int64(999)).
    Return(nil, sql.ErrNoRows)

// DoAndReturn for complex logic
mockRepo.EXPECT().
    Create(gomock.Any(), gomock.Any()).
    DoAndReturn(func(ctx context.Context, user *domain.User) error {
        user.ID = 1
        return nil
    })
```

## Testing Best Practices

### 1. Test Naming

```go
// Good
func TestCreateUser_Success(t *testing.T)
func TestCreateUser_DuplicateEmail(t *testing.T)
func TestGetUserByID_NotFound(t *testing.T)

// Bad
func TestCreateUser(t *testing.T)
func TestUser(t *testing.T)
```

### 2. Arrange-Act-Assert Pattern

```go
func TestExample(t *testing.T) {
    // Arrange - Setup test data and mocks
    ctrl := gomock.NewController(t)
    defer ctrl.Finish()
    mockRepo := mocks.NewMockUserRepository(ctrl)
    
    // Act - Execute the function being tested
    result, err := someFunction()
    
    // Assert - Verify the results
    if err != nil {
        t.Errorf("unexpected error: %v", err)
    }
}
```

### 3. Test Coverage Goals

- Aim for >80% coverage
- Focus on business logic
- Test error cases
- Test edge cases

### 4. What to Test

✅ Business logic in usecases  
✅ Error handling  
✅ Edge cases  
✅ Validation logic  

❌ Third-party libraries  
❌ Simple getters/setters  
❌ Database queries (use integration tests)  

## Integration Tests

For integration tests with real database:

```go
// +build integration

package integration_test

import (
    "testing"
    "github.com/anuryadi/go-boilerplate/pkg/database"
)

func TestUserRepository_Integration(t *testing.T) {
    if testing.Short() {
        t.Skip("Skipping integration test")
    }
    
    // Setup test database
    db := setupTestDB(t)
    defer cleanupTestDB(t, db)
    
    // Run tests
    // ...
}
```

Run integration tests:
```bash
go test -tags=integration ./...
```

## Benchmarking

```go
func BenchmarkCreateUser(b *testing.B) {
    // Setup
    ctrl := gomock.NewController(b)
    defer ctrl.Finish()
    
    mockRepo := mocks.NewMockUserRepository(ctrl)
    uc := usecase.NewUserUsecase(mockRepo)
    
    // Run benchmark
    b.ResetTimer()
    for i := 0; i < b.N; i++ {
        uc.CreateUser(context.Background(), &domain.User{
            Name:  "Test",
            Email: "test@example.com",
        })
    }
}
```

Run benchmarks:
```bash
go test -bench=. ./...
```

## CI/CD Integration

Tests run automatically on:
- Every push to main/develop
- Every pull request
- GitHub Actions workflow

See `.github/workflows/ci.yml` for configuration.

## Troubleshooting

### Mock Not Found

```bash
# Regenerate mocks
make mocks
```

### Test Timeout

```bash
# Increase timeout
go test -timeout 30s ./...
```

### Race Condition Detection

```bash
# Run with race detector
go test -race ./...
```

## Resources

- [Go Testing Package](https://pkg.go.dev/testing)
- [gomock Documentation](https://github.com/uber-go/mock)
- [Table Driven Tests](https://github.com/golang/go/wiki/TableDrivenTests)
