package dto

type CreateUserRequest struct {
	Name  string `json:"name" validate:"required,alphaspace,min=3"`
	Email string `json:"email" validate:"required,email"`
	Phone string `json:"phone" validate:"required,numeric,min=10,max=15"`
}
