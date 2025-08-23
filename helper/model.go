package helper

import (
	"golang-error-handle/models"
	"golang-error-handle/models/dto"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

func MapCreateRequestToUser(req dto.CreateUserRequest) models.User {
	return models.User{
		ID:        primitive.NewObjectID().Hex(),
		Name:      strings.TrimSpace(req.Name),
		Email:     req.Email,
		Phone:     req.Phone,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
}

func MapUpdateUserRequestToUser(req dto.UpdateUserRequest) models.User {
	return models.User{
		Name:      strings.TrimSpace(req.Name),
		Email:     req.Email,
		Phone:     req.Phone,
		UpdatedAt: time.Now(),
	}
}
