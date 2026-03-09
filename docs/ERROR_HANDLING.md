# Error Handling Guide

## Overview

Boilerplate ini menggunakan custom error handling yang konsisten untuk semua endpoint API. Error akan otomatis dimapping ke HTTP status code yang sesuai.

## Error Types

### 1. Not Found (404)
Digunakan ketika resource tidak ditemukan.

```go
apperrors.NewNotFoundError("User not found")
```

**Response:**
```json
{
  "meta": {
    "success": false,
    "message": "User not found",
    "code": 404
  },
  "errors": null
}
```

### 2. Bad Request (400)
Digunakan untuk request yang tidak valid.

```go
apperrors.NewBadRequestError("Invalid input", validationErrors)
```

**Response:**
```json
{
  "meta": {
    "success": false,
    "message": "Invalid input",
    "code": 400
  },
  "errors": {
    "field": "error detail"
  }
}
```

### 3. Conflict (409)
Digunakan ketika resource sudah ada (duplicate).

```go
apperrors.NewConflictError("Email already registered")
```

**Response:**
```json
{
  "meta": {
    "success": false,
    "message": "Email already registered",
    "code": 409
  },
  "errors": null
}
```

### 4. Unauthorized (401)
Digunakan untuk authentication error.

```go
apperrors.NewUnauthorizedError("Invalid credentials")
```

### 5. Forbidden (403)
Digunakan untuk authorization error.

```go
apperrors.NewForbiddenError("Access denied")
```

### 6. Internal Server Error (500)
Digunakan untuk error yang tidak terduga.

```go
apperrors.NewInternalServerError("Failed to process request")
```

## Usage in Layers

### Repository Layer
Repository hanya return error dari database tanpa wrapping:

```go
func (r *userRepository) GetByID(ctx context.Context, id int64) (*domain.User, error) {
    var user domain.User
    err := r.db.GetContext(ctx, &user, query, id)
    if err != nil {
        return nil, err  // Return raw error
    }
    return &user, nil
}
```

### Usecase Layer
Usecase melakukan mapping error ke custom AppError:

```go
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
```

### Handler Layer
Handler hanya return error, middleware akan handle response:

```go
func (h *UserHandler) GetUserByID(c echo.Context) error {
    user, err := h.userUsecase.GetUserByID(c.Request().Context(), id)
    if err != nil {
        return err  // Error handler middleware will process this
    }
    return c.JSON(http.StatusOK, dto.NewSuccessResponse("Success", 200, user))
}
```

## Custom Error Handler

Error handler middleware (`CustomHTTPErrorHandler`) otomatis:
1. Mapping custom AppError ke HTTP status code
2. Format response sesuai standard
3. Log error untuk 5xx status
4. Handle Echo's HTTPError

## Example: Complete Flow

```go
// 1. Repository - Return raw error
func (r *userRepository) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
    var user domain.User
    err := r.db.GetContext(ctx, &user, query, email)
    return &user, err  // sql.ErrNoRows if not found
}

// 2. Usecase - Map to custom error
func (u *userUsecase) CreateUser(ctx context.Context, user *domain.User) error {
    existing, err := u.userRepo.GetByEmail(ctx, user.Email)
    if err != nil && !errors.Is(err, sql.ErrNoRows) {
        return apperrors.NewInternalServerError("Database error")
    }
    
    if existing != nil {
        return apperrors.NewConflictError("Email already registered")
    }
    
    return u.userRepo.Create(ctx, user)
}

// 3. Handler - Just return error
func (h *UserHandler) CreateUser(c echo.Context) error {
    if err := h.userUsecase.CreateUser(ctx, user); err != nil {
        return err  // Middleware handles the rest
    }
    return c.JSON(201, dto.NewSuccessResponse("Created", 201, user))
}
```

## Benefits

1. **Konsisten**: Semua error response mengikuti format yang sama
2. **Clean**: Handler tidak perlu mapping error ke status code
3. **Maintainable**: Error logic terpusat di usecase layer
4. **Testable**: Mudah untuk test error scenarios
