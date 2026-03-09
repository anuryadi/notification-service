package dto

type CreateUserRequest struct {
	Name  string `json:"name" validate:"required,min=3,max=255"`
	Email string `json:"email" validate:"required,email"`
}

type UserListRequest struct {
	Page  int `query:"page"`
	Limit int `query:"limit"`
}

type GetUserByIDRequest struct {
	ID int64 `param:"id" validate:"required,min=1"`
}
