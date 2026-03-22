package main

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"az-food-trailer-temp/backend/internal/config"
	"az-food-trailer-temp/backend/internal/database"
	"az-food-trailer-temp/backend/internal/handlers"
	"az-food-trailer-temp/backend/internal/middleware"
	"az-food-trailer-temp/backend/internal/repositories"
	"az-food-trailer-temp/backend/internal/services"

	_ "az-food-trailer-temp/backend/docs" // Import swagger docs

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/gofiber/swagger"
)

// @title AZ Food Trailer API
// @version 1.0
// @description API for AZ Food Trailer Temp platform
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
	// Load configuration
	cfg := config.Load()

	// Initialize database
	db, err := database.Connect(cfg.DatabaseURL)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer db.Close()

	// Run migrations
	if err := database.RunMigrations(cfg.DatabaseURL); err != nil {
		log.Fatal("Failed to run migrations:", err)
	}

	// Initialize Redis (unused for now, TODO: implement caching)
	// redis, err := database.ConnectRedis(cfg.RedisURL)
	// if err != nil {
	// 	log.Fatal("Failed to connect to Redis:", err)
	// }

	// Initialize repositories
	userRepo := repositories.NewUserRepository(db)
	inspectionRepo := repositories.NewInspectionRepository(db)
	trailerRepo := repositories.NewTrailerRepository(db)
	alertRepo := repositories.NewAlertRepository(db)

	// Initialize services
	authService := services.NewAuthService(userRepo, cfg.JWTSecret)
	userService := services.NewUserService(userRepo)
	alertService := services.NewAlertService(alertRepo, trailerRepo)
	trailerService := services.NewTrailerService(trailerRepo, alertService)
	inspectionService := services.NewInspectionService(inspectionRepo, trailerRepo, alertRepo, alertService)

	// Initialize handlers
	authHandler := handlers.NewAuthHandler(authService)
	userHandler := handlers.NewUserHandler(userService)
	inspectionHandler := handlers.NewInspectionHandler(inspectionService, trailerService, alertService)
	trailerHandler := handlers.NewTrailerHandler(trailerService, inspectionService, alertService)
	alertHandler := handlers.NewAlertHandler(alertService, inspectionService)

	// Initialize Fiber app
	app := fiber.New(fiber.Config{
		ErrorHandler: middleware.ErrorHandler,
		ReadTimeout:  time.Second * 30,
		WriteTimeout: time.Second * 30,
	})

	// Global middleware
	app.Use(recover.New())
	app.Use(logger.New(logger.Config{
		Format: "${time} ${status} ${method} ${path} ${latency}\n",
	}))
	app.Use(cors.New(cors.Config{
		AllowOrigins:     cfg.CORSOrigins,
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
		})
	})

	// Swagger documentation
	app.Get("/swagger/*", swagger.HandlerDefault)

	// API routes
	api := app.Group("/api/v1")

	// API info endpoint
	api.Get("/", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"name":        "Food Trailer Inspection API",
			"version":     "1.0.0",
			"description": "Field inspection system for trailer monitoring and compliance",
			"features": []string{
				"Security Professional Authentication",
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
				"trailers":    "/trailers",
				"alerts":      "/alerts",
				"users":       "/users",
			},
		})
	})

	// Auth routes (no authentication required)
	auth := api.Group("/auth")
	auth.Post("/register", authHandler.Register)
	auth.Post("/login", authHandler.Login)

	// Health check
	api.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status":  "ok",
			"message": "Food Trailer Inspection API is running",
		})
	})

	// Protected routes (authentication required)
	protected := api.Use(middleware.JWTMiddleware(cfg.JWTSecret))

	// Auth logout (requires valid token)
	protected.Post("/auth/logout", authHandler.Logout)

	// User routes
	users := protected.Group("/users")
	users.Get("/profile", userHandler.GetProfile)
	users.Put("/profile", userHandler.UpdateProfile)
	users.Get("/:id", userHandler.GetUser)        // Admin only
	users.Get("/", userHandler.ListUsers)         // Admin only
	users.Get("/stats", userHandler.GetUserStats) // Admin only

	// Inspection routes
	inspections := protected.Group("/inspections")
	inspections.Post("/", inspectionHandler.CreateInspection)
	inspections.Get("/", inspectionHandler.GetInspections)
	inspections.Get("/:id", inspectionHandler.GetInspection)
	inspections.Put("/:id", inspectionHandler.UpdateInspection)
	inspections.Delete("/:id", inspectionHandler.DeleteInspection)
	inspections.Put("/:id/submit", inspectionHandler.SubmitInspection)
	inspections.Get("/:id/summary", inspectionHandler.GetInspectionSummary)
	inspections.Get("/:id/trailers", inspectionHandler.GetInspectionTrailers)
	inspections.Get("/:id/alerts", inspectionHandler.GetInspectionAlerts)

	// Trailer routes (nested under inspections for creation)
	inspections.Post("/:inspection_id/trailers", trailerHandler.CreateTrailer)

	// Individual trailer routes
	trailers := protected.Group("/trailers")
	trailers.Get("/:id", trailerHandler.GetTrailer)
	trailers.Put("/:id", trailerHandler.UpdateTrailer)
	trailers.Delete("/:id", trailerHandler.DeleteTrailer)
	trailers.Get("/:id/stats", trailerHandler.GetTrailerStats)
	trailers.Get("/:id/alerts", trailerHandler.GetTrailerAlerts)
	// Photo upload route for specific trailers
	trailers.Post("/:id/photo", func(c *fiber.Ctx) error {
		// Get trailer ID from URL
		trailerId := c.Params("id")

		// Get the uploaded file
		file, err := c.FormFile("photo")
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "No photo file provided",
			})
		}

		// For now, simulate successful upload using file info - TODO: implement S3 upload
		// Generate a mock URL and filename using actual file info
		fileExt := "jpg" // Default extension
		if file.Header.Get("Content-Type") == "image/png" {
			fileExt = "png"
		}

		photoUrl := fmt.Sprintf("https://s3.amazonaws.com/food-trailer-photos/trailer-%s-%d.%s",
			trailerId, time.Now().Unix(), fileExt)
		filename := fmt.Sprintf("trailer-%s-%d.%s", trailerId, time.Now().Unix(), fileExt)

		return c.JSON(fiber.Map{
			"data": fiber.Map{
				"photoUrl": photoUrl,
				"filename": filename,
				"size":     file.Size,
			},
			"message": "Photo uploaded successfully (simulated)",
		})
	})

	// Alert routes
	alerts := protected.Group("/alerts")
	alerts.Get("/", alertHandler.GetActiveAlerts)
	alerts.Get("/summary", alertHandler.GetAlertSummary)
	alerts.Get("/:id", alertHandler.GetAlert)
	alerts.Put("/:id/resolve", alertHandler.ResolveAlert)
	alerts.Put("/:id/acknowledge", alertHandler.AcknowledgeAlert)

	// Upload endpoint for photos (basic implementation)
	protected.Post("/upload", func(c *fiber.Ctx) error {
		// Get the uploaded file
		file, err := c.FormFile("photo")
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "No photo file provided",
			})
		}

		// For now, simulate successful upload using file info - TODO: implement S3 upload
		// Generate a mock URL and filename using actual file info
		fileExt := "jpg" // Default extension
		if file.Header.Get("Content-Type") == "image/png" {
			fileExt = "png"
		}

		photoUrl := fmt.Sprintf("https://s3.amazonaws.com/food-trailer-photos/upload-%d.%s",
			time.Now().Unix(), fileExt)
		filename := fmt.Sprintf("upload-%d.%s", time.Now().Unix(), fileExt)

		return c.JSON(fiber.Map{
			"data": fiber.Map{
				"photoUrl": photoUrl,
				"filename": filename,
				"size":     file.Size,
			},
			"message": "Photo uploaded successfully (simulated)",
			"status":  "success",
		})
	})

	// Start server
	port := cfg.Port
	if port == "" {
		port = "8080"
	}

	log.Printf("🚀 Food Trailer Inspection API starting on port %s", port)
	log.Printf("🌐 API accessible at: http://localhost:%s", port)
	log.Printf("📋 API docs at: http://localhost:%s/api/v1", port)
	log.Printf("❤️  Health check at: http://localhost:%s/health", port)
	log.Printf("🛠️  Database: %s", cfg.DatabaseURL)
	log.Printf("🔧 CORS Origins: %s", cfg.CORSOrigins)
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

	log.Println("Server is shutting down...")

	if err := app.Shutdown(); err != nil {
		log.Fatal("Server forced to shutdown:", err)
	}

	log.Println("Server exited")
}
