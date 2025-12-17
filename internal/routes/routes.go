package routes

import (
	"github.com/gofiber/fiber/v2"

	"backend/internal/handler"
	"backend/internal/middleware"
)

func SetupRoutes(app *fiber.App, userHandler *handler.UserHandler) {
	// Apply middleware globally
	app.Use(middleware.RequestID())
	app.Use(middleware.RequestLogger())

	// User routes (matching spec: /users, not /api/users)
	users := app.Group("/users")
	{
		users.Post("/", userHandler.CreateUser)
		users.Get("/", userHandler.ListUsers)
		users.Get("/:id", userHandler.GetUserByID)
		users.Put("/:id", userHandler.UpdateUser)
		users.Delete("/:id", userHandler.DeleteUser)
	}

	// Health check
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status": "ok",
		})
	})
}

