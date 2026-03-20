package dto

import "github.com/anuryadi/notification-service/internal/domain"

type Meta struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Code    int    `json:"code"`
}

type Response struct {
	Meta Meta `json:"meta"`
	Data any  `json:"data,omitempty"`
}

type ErrorResponse struct {
	Meta   Meta `json:"meta"`
	Errors any  `json:"errors,omitempty"`
}

type PaginatedResponse struct {
	Meta       Meta               `json:"meta"`
	Data       any                `json:"data"`
	Pagination *domain.Pagination `json:"pagination"`
}

func NewSuccessResponse(message string, code int, data any) Response {
	return Response{
		Meta: Meta{
			Success: true,
			Message: message,
			Code:    code,
		},
		Data: data,
	}
}

func NewErrorResponse(message string, code int, errors any) ErrorResponse {
	return ErrorResponse{
		Meta: Meta{
			Success: false,
			Message: message,
			Code:    code,
		},
		Errors: errors,
	}
}

func NewPaginatedResponse(message string, code int, data any, pagination *domain.Pagination) PaginatedResponse {
	return PaginatedResponse{
		Meta: Meta{
			Success: true,
			Message: message,
			Code:    code,
		},
		Data:       data,
		Pagination: pagination,
	}
}
