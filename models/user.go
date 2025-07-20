package models

import "time"

type User struct {
	ID        string    `json:"id,omitempty" bson:"_id, omitempty"`
	Name      string    `json:"name" bson:"name" validate:"required,min=3"`
	Email     string    `json:"email" bson:"email" validate:"required,email"`
	Phone     string    `json:"phone" bson:"phone" validate:"required,numeric,min=10,max=15"`
	CreatedAt time.Time `json:"created_at" bson:"created_at"`
	UpdatedAt time.Time `json:"updated_at" bson:"updated_at"`
}
