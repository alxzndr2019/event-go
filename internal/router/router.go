package router

import (
	"events-go/internal/user"

	"github.com/gofiber/fiber/v3"
)


func Register(app *fiber.App, userHandler *user.Handler) {
	api := app.Group("/api/v1")

	users := api.Group("/users")
	users.Post("/", userHandler.Register)
	users.Get("/:id", userHandler.GetByID)
}


