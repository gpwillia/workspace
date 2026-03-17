package handlers

import (
	"github.com/gofiber/fiber/v2"
)

// SetupRoutes configures all application routes
func SetupRoutes(app *fiber.App) {
	// Get JWT secret from environment (this should be set in production)
	jwtSecret := "your-super-secret-jwt-key" // TODO: Get from environment variable
	
	authHandler := NewAuthHandler(jwtSecret)

	// API routes
	api := app.Group("/api/v1")

	// Authentication routes
	auth := api.Group("/auth")
	auth.Post("/login", authHandler.Login)
	auth.Post("/register", authHandler.Register)
	auth.Post("/logout", authHandler.Logout)

	// Health check
	api.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status":  "ok",
			"message": "API is running",
		})
	})

	// Protected routes (TODO: Add JWT middleware)
	// protected := api.Group("/protected", middleware.JWTMiddleware())
}