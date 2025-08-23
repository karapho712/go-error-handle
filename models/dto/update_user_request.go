package dto

type UpdateUserRequest struct {
	Name  string `json:"name" validate:"omitempty,min=3,alphaSpace"`
	Email string `json:"email" validate:"omitempty,email"`
	Phone string `json:"phone" validate:"omitempty,numeric,min=10,max=15"`
}
