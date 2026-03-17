package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
)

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

	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		databaseURL = "postgres://postgres:password@localhost:5432/food_trailer_db?sslmode=disable"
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
		Format: "${time} ${status} ${method} ${path} ${latency}\n",
	}))
	app.Use(cors.New(cors.Config{
		AllowOrigins:     corsOrigins,
		AllowMethods:     "GET,POST,PUT,DELETE,OPTIONS",
		AllowHeaders:     "Origin,Content-Type,Accept,Authorization",
		AllowCredentials: true,
	}))

	// Root endpoint
	app.Get("/", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"message":     "🚀 Food Trailer Inspection API is running!",
			"version":     "1.0.0",
			"environment": "development",
			"system":      "Inspection Data Collection System",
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
			"status":    "✅ healthy",
			"timestamp": time.Now().Unix(),
			"version":   "1.0.0",
			"service":   "Food Trailer Inspection API",
		})
	})

	// API routes
	api := app.Group("/api/v1")

	// API info endpoint
	api.Get("/", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"name":        "Food Trailer Inspection API",
			"version":     "1.0.0",
			"description": "Field inspection system for trailer monitoring and compliance",
			"features":    []string{
				"Inspector Authentication", 
				"Inspection Session Management",
				"Trailer Data Collection",
				"Temperature Monitoring",
				"Gas Level Tracking",
				"GPS Location Capture",
				"Photo Upload Support",
				"Real-time Alerts",
				"SMS Notifications",
			},
			"endpoints": fiber.Map{
				"auth":        "/auth",
				"inspections": "/inspections",
				"trailers":    "/inspections/:id/trailers",
				"alerts":      "/alerts",
				"uploads":     "/upload",
			},
		})
	})

	// Authentication routes - placeholder for now
	auth := api.Group("/auth")
	auth.Post("/login", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"message": "🔑 Login endpoint ready - Implementation in progress",
			"note":    "Use test credentials: username='test', password='ShamrocK!'",
			"status":  "placeholder",
		})
	})

	// Inspection routes 
	inspections := api.Group("/inspections")
	inspections.Get("/", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"message": "📋 Inspections endpoint - Ready for implementation",
			"data":    []interface{}{},
			"actions": []string{"GET /inspections", "POST /inspections", "PUT /inspections/:id/submit"},
		})
	})

	inspections.Post("/", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"message": "✏️  Create inspection - Ready for implementation",
			"example": fiber.Map{
				"title":     "Morning Route - March 17, 2026",
				"routeType": "morning_route",
				"notes":     "Standard compliance inspection",
			},
		})
	})

	// Trailer routes 
	trailers := api.Group("/trailers")
	trailers.Get("/", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"message": "🚛 Trailers endpoint - Ready for implementation",
			"data":    []interface{}{},
			"fields":  []string{"trailerNumber", "area", "slotNumber", "gasLevel", "temperatureReadings", "photo", "gps"},
		})
	})

	// Alerts routes
	alerts := api.Group("/alerts")
	alerts.Get("/", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"message": "🚨 Alerts endpoint - Ready for implementation",
			"types":   []string{"high_temp", "low_temp", "low_gas", "missing_data"},
			"data":    []interface{}{},
		})
	})

	// Upload endpoint for photos
	api.Post("/upload", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"message": "📸 Photo upload - Ready for S3 integration",
			"status":  "placeholder",
			"maxSize": "10MB",
			"formats": []string{"jpg", "jpeg", "png", "heic"},
		})
	})

	// Start server
	log.Printf("🚀 Food Trailer Inspection API starting on port %s", port)
	log.Printf("🌐 API accessible at: http://localhost:%s", port)
	log.Printf("📋 API docs at: http://localhost:%s/api/v1", port)
	log.Printf("❤️  Health check at: http://localhost:%s/health", port)
	log.Printf("🛠️  Database URL: %s", databaseURL)
	log.Printf("🔧 CORS Origins: %s", corsOrigins)
	log.Println("📄 System: Food Trailer Inspection Data Collection")
	log.Println("✅ Ready to receive inspection data!")
	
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