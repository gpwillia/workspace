package main

import (
	"log"
	"time"

	_ "az-food-trailer-temp/backend/docs" // Import generated docs

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/gofiber/swagger"
)

// @title AZ Food Trailer Inspection API
// @version 1.0
// @description API for AZ Food Trailer Inspection system
// @termsOfService http://swagger.io/terms/

// @contact.name API Support
// @contact.url http://www.swagger.io/support
// @contact.email support@swagger.io

// @license.name MIT
// @license.url https://opensource.org/licenses/MIT

// @host localhost:8080
// @BasePath /api/v1
// @schemes http https

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
func main() {
	// Initialize Fiber app
	app := fiber.New(fiber.Config{
		ReadTimeout:  time.Second * 30,
		WriteTimeout: time.Second * 30,
	})

	// Global middleware
	app.Use(recover.New())
	app.Use(logger.New(logger.Config{
		Format: "${time} ${status} ${method} ${path} ${latency}\n",
	}))
	app.Use(cors.New(cors.Config{
		AllowOrigins:     "http://localhost:5173,http://localhost:3000",
		AllowMethods:     "GET,POST,PUT,DELETE,OPTIONS",
		AllowHeaders:     "Origin,Content-Type,Accept,Authorization",
		AllowCredentials: true,
	}))

	// Health check
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status":    "healthy",
			"timestamp": time.Now().Unix(),
			"version":   "1.0.0",
			"message":   "Food Trailer Inspection API is running",
		})
	})

	// Root route
	app.Get("/", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"service": "Food Trailer Inspection API",
			"version": "1.0.0",
			"status":  "running",
			"docs":    "http://localhost:8080/swagger/",
			"health":  "http://localhost:8080/health",
		})
	})

	// Swagger documentation
	app.Get("/swagger/*", swagger.HandlerDefault)

	// API routes
	api := app.Group("/api/v1")

	// API info endpoint
	api.Get("/", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"message": "Food Trailer Inspection API v1.0",
			"docs":    "http://localhost:8080/swagger/",
			"endpoints": []string{
				"GET  /api/v1/inspections",
				"POST /api/v1/inspections",
				"GET  /api/v1/trailers",
				"POST /api/v1/trailers",
				"GET  /api/v1/alerts",
				"POST /api/v1/auth/login",
			},
			"note": "Database connection required for full functionality",
		})
	})

	// Demo endpoints (without database)
	api.Get("/inspections", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"message":       "Inspections endpoint - requires database connection",
			"documentation": "http://localhost:8080/swagger/",
		})
	})

	api.Get("/trailers", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"message":       "Trailers endpoint - requires database connection",
			"documentation": "http://localhost:8080/swagger/",
		})
	})

	api.Get("/alerts", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"message":       "Alerts endpoint - requires database connection",
			"documentation": "http://localhost:8080/swagger/",
		})
	})

	// Start server
	log.Println("🚀 Food Trailer Inspection API starting on port 8080")
	log.Println("🌐 API accessible at: http://localhost:8080")
	log.Println("📋 API docs at: http://localhost:8080/swagger/")
	log.Println("❤️  Health check at: http://localhost:8080/health")
	log.Println("📊 API endpoints at: http://localhost:8080/api/v1")
	log.Println("✅ Server ready (database connection not required for docs)")

	if err := app.Listen(":8080"); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
