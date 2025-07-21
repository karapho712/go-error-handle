package handler

import (
	"context"
	"golang-error-handle/common"
	"golang-error-handle/config"
	"golang-error-handle/helper"
	"golang-error-handle/models/dto"
	"time"

	"github.com/gofiber/fiber/v2"
)

func CreateUser(c *fiber.Ctx) error {
	var req dto.CreateUserRequest

	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "failed",
			"message": "Invalid request body",
		})
	}

	errors, err := common.ValidateRequest(&req)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "failed",
			"message": "Validation failed",
			"errors":  errors,
		})
	}

	// Mapping DTO to entity
	user := helper.MapCreateRequestToUser(req)

	collection := config.GetCollection("users")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, errInsert := collection.InsertOne(ctx, user)
	if errInsert != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "failed",
			"message": "Failed to insert user",
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"status":  "success",
		"message": "User created successfully",
		"data":    user,
	})
}
