# Authentication Guide

## JWT Authentication

Boilerplate ini sudah include JWT authentication helper yang siap digunakan.

## Setup

### 1. Configure JWT Secret

Edit `.env`:
```bash
JWT_SECRET=your-super-secret-key-change-in-production
JWT_EXPIRATION=24h
```

### 2. Generate Token

```go
import "github.com/anuryadi/go-boilerplate/pkg/jwt"

jwtManager := jwt.NewJWTManager(cfg.JWT.Secret, cfg.JWT.Expiration)

// Generate token after successful login
token, err := jwtManager.Generate(user.ID, user.Email)
if err != nil {
    return err
}

// Return token to client
return c.JSON(200, map[string]string{
    "token": token,
})
```

### 3. Protect Routes

```go
import custommw "github.com/anuryadi/go-boilerplate/internal/delivery/http/middleware"

// In route setup
jwtManager := jwt.NewJWTManager(cfg.JWT.Secret, cfg.JWT.Expiration)

// Protected routes
protected := v1.Group("")
protected.Use(custommw.JWTAuth(jwtManager))
{
    protected.GET("/profile", userHandler.GetProfile)
    protected.PUT("/profile", userHandler.UpdateProfile)
}
```

### 4. Access User Info in Handler

```go
func (h *UserHandler) GetProfile(c echo.Context) error {
    userID := c.Get("user_id").(int64)
    email := c.Get("email").(string)
    
    // Use userID to fetch user data
    user, err := h.userUsecase.GetUserByID(c.Request().Context(), userID)
    // ...
}
```

## Example: Login Flow

### 1. Create Login Handler

```go
type LoginRequest struct {
    Email    string `json:"email" validate:"required,email"`
    Password string `json:"password" validate:"required"`
}

func (h *AuthHandler) Login(c echo.Context) error {
    var req LoginRequest
    if err := c.Bind(&req); err != nil {
        return echo.NewHTTPError(http.StatusBadRequest, "Invalid request")
    }
    
    // Validate user credentials
    user, err := h.authUsecase.ValidateCredentials(c.Request().Context(), req.Email, req.Password)
    if err != nil {
        return echo.NewHTTPError(http.StatusUnauthorized, "Invalid credentials")
    }
    
    // Generate JWT token
    token, err := h.jwtManager.Generate(user.ID, user.Email)
    if err != nil {
        return apperrors.NewInternalServerError("Failed to generate token")
    }
    
    return c.JSON(http.StatusOK, dto.NewSuccessResponse("Login successful", 200, map[string]string{
        "token": token,
    }))
}
```

### 2. Client Usage

```bash
# Login
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"user@example.com","password":"password123"}'

# Response
{
  "meta": {
    "success": true,
    "message": "Login successful",
    "code": 200
  },
  "data": {
    "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
  }
}

# Use token in protected routes
curl http://localhost:8080/api/v1/profile \
  -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
```

## Password Hashing

Use the password helper for secure password storage:

```go
import "github.com/anuryadi/go-boilerplate/pkg/password"

// Hash password before storing
hashedPassword, err := password.Hash(plainPassword)
if err != nil {
    return err
}

// Store hashedPassword in database
user.Password = hashedPassword

// Verify password during login
if !password.Verify(plainPassword, user.Password) {
    return errors.New("invalid password")
}
```

## Security Best Practices

1. **Never log JWT tokens**
2. **Use HTTPS in production**
3. **Set strong JWT secret** (min 32 characters)
4. **Implement token refresh** for long-lived sessions
5. **Store tokens securely** on client (httpOnly cookies recommended)
6. **Implement logout** (token blacklist with Redis)
7. **Rate limit login attempts**

## Token Refresh (Optional)

For implementing refresh tokens:

```go
// Generate both access and refresh tokens
accessToken, _ := jwtManager.Generate(userID, email)
refreshToken, _ := jwtManager.GenerateRefresh(userID) // Longer expiration

// Store refresh token in Redis
cache.Set(ctx, fmt.Sprintf("refresh:%d", userID), refreshToken, 7*24*time.Hour)

// Refresh endpoint
func (h *AuthHandler) Refresh(c echo.Context) error {
    // Verify refresh token
    // Generate new access token
    // Return new access token
}
```
