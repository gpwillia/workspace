package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"az-food-trailer-temp/backend/internal/handlers"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
)

// @title Food Trailer Inspection API
// @version 1.0
// @description API for Food Trailer Inspection System - Field data collection and monitoring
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
	// Load configuration from environment variables
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	corsOrigins := os.Getenv("CORS_ORIGINS")
	if corsOrigins == "" {
		corsOrigins = "http://localhost:5173,http://localhost:3000"
	}

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		jwtSecret = "your-super-secret-jwt-key-change-in-production"
		log.Println("Warning: Using default JWT secret. Set JWT_SECRET environment variable in production.")
	}

	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		databaseURL = "postgres://postgres:password@localhost:5432/food_trailer_db?sslmode=disable"
		log.Println("Info: Using default database connection. Set DATABASE_URL environment variable for production.")
	}

	// Initialize Fiber app
	app := fiber.New(fiber.Config{
		ReadTimeout:  time.Second * 30,
		WriteTimeout: time.Second * 30,
		BodyLimit:    10 * 1024 * 1024, // 10MB for photo uploads
	})

	// Global middleware
	app.Use(recover.New())
	app.Use(logger.New(logger.Config{
		Format: "${time} ${status} ${method} ${path} ${latency} ${bytesSent}b\n",
	}))
	app.Use(cors.New(cors.Config{
		AllowOrigins:     corsOrigins,
		AllowMethods:     "GET,POST,PUT,DELETE,OPTIONS",
		AllowHeaders:     "Origin,Content-Type,Accept,Authorization",
		AllowCredentials: true,
	}))

	// Initialize handlers
	authHandler := handlers.NewAuthHandler(jwtSecret)

	// Root endpoint
	app.Get("/", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"message":     "Food Trailer Inspection API is running!",
			"version":     "1.0.0",
			"environment": "development",
			"endpoints": fiber.Map{
				"health":      "/health",
				"api":         "/api/v1",
				"auth":        "/api/v1/auth/login",
				"inspections": "/api/v1/inspections",
			},
		})
	})

	// Health check endpoints
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status":    "healthy",
			"timestamp": time.Now().Unix(),
			"version":   "1.0.0",
			"uptime":    time.Since(time.Now()).String(),
		})
	})

	app.Get("/health/ready", func(c *fiber.Ctx) error {
		// TODO: Add database connectivity check
		return c.JSON(fiber.Map{
			"status":   "ready",
			"database": "connected", // Placeholder
			"services": fiber.Map{
				"postgres": "connected",
				"redis":    "connected",
				"s3":       "available",
			},
		})
	})

	// API routes
	api := app.Group("/api/v1")

	// API info endpoint
	api.Get("/", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"name":        "Food Trailer Inspection API",
			"version":     "1.0.0",
			"description": "Field inspection system for food trailer monitoring",
			"endpoints": fiber.Map{
				"auth":        "/auth",
				"inspections": "/inspections",
				"trailers":    "/inspections/:id/trailers",
				"alerts":      "/alerts",
				"settings":    "/settings",
			},
		})
	})

	// Health check for API
	api.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status":  "ok",
			"service": "Food Trailer Inspection API",
			"message": "API is running and ready to process inspection data",
		})
	})

	// Authentication routes
	auth := api.Group("/auth")
	auth.Post("/login", authHandler.Login)
	auth.Post("/register", authHandler.Register)
	auth.Post("/logout", authHandler.Logout)

	// TODO: Protected routes (will be added when database connection is implemented)
	// protected := api.Use(middleware.AuthMiddleware(jwtSecret))
	
	// Inspection routes - placeholders for now
	inspections := api.Group("/inspections")
	inspections.Get("/", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"message": "Inspections endpoint - ready for implementation",
			"data":    []interface{}{},
			"status":  "placeholder",
		})
	})

	inspections.Post("/", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"message": "Create inspection - ready for implementation",
			"status":  "placeholder",
		})
	})

	// Trailer routes - placeholders
	trailers := api.Group("/trailers")
	trailers.Get("/", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"message": "Trailers endpoint - ready for implementation",
			"data":    []interface{}{},
			"status":  "placeholder",
		})
	})

	// Alerts routes - placeholders  
	alerts := api.Group("/alerts")
	alerts.Get("/", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"message": "Alerts endpoint - ready for implementation",
			"data":    []interface{}{},
			"status":  "placeholder",
		})
	})

	// Upload endpoint for photos - placeholder
	api.Post("/upload", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"message": "Photo upload - ready for implementation",
			"status":  "placeholder",
		})
	})

	// Start server
	log.Printf("🚀 Food Trailer Inspection API starting on port %s", port)
	log.Printf("🔑 Test credentials: username='test', password='ShamrocK!'")
	log.Printf("🌐 API accessible at: http://localhost:%s", port)
	log.Printf("📋 API docs at: http://localhost:%s/api/v1", port)
	log.Printf("❤️  Health check at: http://localhost:%s/health", port)
	log.Printf("🛠️  Database URL: %s", databaseURL)
	
	// Graceful shutdown
	go func() {
		if err := app.Listen(":" + port); err != nil {
			log.Fatal("❌ Server failed to start:", err)
		}
	}()

	// Wait for interrupt signal to gracefully shutdown the server
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("⏹️  Server is shutting down...")

	if err := app.Shutdown(); err != nil {
		log.Fatal("❌ Server forced to shutdown:", err)
	}

	log.Println("✅ Server exited successfully")
}