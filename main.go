package main

import (
	"golang-error-handle/common"
	"golang-error-handle/config"
	"golang-error-handle/handler"

	"github.com/gofiber/fiber/v2"
)

func main() {
	app := fiber.New()
	common.InitValidator()

	// Connect to mongodb
	config.ConnectMongo()

	// Routes
	app.Post("/users", handler.CreateUser)

	// Start server
	app.Listen(":3099")
}
