package handler

import (
	"net/http"

	"github.com/anuryadi/notification-service/internal/delivery/http/dto"
	"github.com/anuryadi/notification-service/internal/domain"
	"github.com/anuryadi/notification-service/pkg/validator"
	"github.com/labstack/echo/v4"
)

type UserHandler struct {
	userUsecase domain.UserUsecase
	validator   *validator.CustomValidator
}

func NewUserHandler(userUsecase domain.UserUsecase, validator *validator.CustomValidator) *UserHandler {
	return &UserHandler{
		userUsecase: userUsecase,
		validator:   validator,
	}
}

// CreateUser godoc
// @Summary Create a new user
// @Tags users
// @Accept json
// @Produce json
// @Param request body dto.CreateUserRequest true "User data"
// @Success 201 {object} dto.Response
// @Failure 400 {object} dto.ErrorResponse
// @Failure 409 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /api/v1/users [post]
func (h *UserHandler) CreateUser(c echo.Context) error {
	var req dto.CreateUserRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid request body")
	}

	if validationErrors := h.validator.Validate(req); validationErrors != nil {
		return c.JSON(http.StatusBadRequest, dto.NewErrorResponse("Validation failed", http.StatusBadRequest, validationErrors))
	}

	user := &domain.User{
		Name:  req.Name,
		Email: req.Email,
	}

	if err := h.userUsecase.CreateUser(c.Request().Context(), user); err != nil {
		return err
	}

	return c.JSON(http.StatusCreated, dto.NewSuccessResponse("User created successfully", http.StatusCreated, user))
}

// GetUserList godoc
// @Summary Get list of users with pagination
// @Tags users
// @Accept json
// @Produce json
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Items per page" default(10)
// @Success 200 {object} dto.PaginatedResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /api/v1/users [get]
func (h *UserHandler) GetUserList(c echo.Context) error {
	var req dto.UserListRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid query parameters")
	}

	users, pagination, err := h.userUsecase.GetUserList(c.Request().Context(), req.Page, req.Limit)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, dto.NewPaginatedResponse("Users retrieved successfully", http.StatusOK, users, pagination))
}

// GetUserByID godoc
// @Summary Get user by ID
// @Tags users
// @Accept json
// @Produce json
// @Param id path int true "User ID"
// @Success 200 {object} dto.Response
// @Failure 404 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /api/v1/users/{id} [get]
func (h *UserHandler) GetUserByID(c echo.Context) error {
	var req dto.GetUserByIDRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid user ID")
	}

	user, err := h.userUsecase.GetUserByID(c.Request().Context(), req.ID)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, dto.NewSuccessResponse("User retrieved successfully", http.StatusOK, user))
}
