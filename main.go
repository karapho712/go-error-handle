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
	app.Get("/users", handler.GetUsers)
	app.Get("/users/:id", handler.GetUser)
	app.Post("/users", handler.CreateUser)
	app.Patch("/users/:id", handler.UpdateUser)
	app.Delete("/users/:id", handler.DeleteUser)

	// Start server
	app.Listen(":3099")
}
