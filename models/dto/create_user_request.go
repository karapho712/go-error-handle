package dto

type CreateUserRequest struct {
	Name  string `json:"name" validate:"required,min=3,alphaSpace"`
	Email string `json:"email" validate:"required,email"`
	Phone string `json:"phone" validate:"required,numeric,min=10,max=15"`
}
