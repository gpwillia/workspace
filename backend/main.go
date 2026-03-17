package main

import (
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

	// Initialize Redis
	redis, err := database.ConnectRedis(cfg.RedisURL)
	if err != nil {
		log.Fatal("Failed to connect to Redis:", err)
	}

	// Initialize repositories
	userRepo := repositories.NewUserRepository(db)
	trailerRepo := repositories.NewTrailerRepository(db)
	menuRepo := repositories.NewMenuRepository(db)
	orderRepo := repositories.NewOrderRepository(db)

	// Initialize services
	authService := services.NewAuthService(userRepo, cfg.JWTSecret)
	userService := services.NewUserService(userRepo)
	trailerService := services.NewTrailerService(trailerRepo)
	menuService := services.NewMenuService(menuRepo)
	orderService := services.NewOrderService(orderRepo)

	// Initialize handlers
	authHandler := handlers.NewAuthHandler(authService)
	userHandler := handlers.NewUserHandler(userService)
	trailerHandler := handlers.NewTrailerHandler(trailerService)
	menuHandler := handlers.NewMenuHandler(menuService)
	orderHandler := handlers.NewOrderHandler(orderService)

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

	// Auth routes (no authentication required)
	auth := api.Group("/auth")
	auth.Post("/register", authHandler.Register)
	auth.Post("/login", authHandler.Login)
	auth.Post("/refresh", authHandler.RefreshToken)

	// Public routes
	api.Get("/trailers", trailerHandler.GetTrailers)
	api.Get("/trailers/:id", trailerHandler.GetTrailer)
	api.Get("/trailers/:id/menu", menuHandler.GetTrailerMenu)
	api.Get("/locations/search", trailerHandler.SearchLocations)

	// Protected routes (authentication required)
	protected := api.Use(middleware.AuthMiddleware(cfg.JWTSecret))

	// User routes
	users := protected.Group("/users")
	users.Get("/profile", userHandler.GetProfile)
	users.Put("/profile", userHandler.UpdateProfile)

	// Auth logout (requires valid token)
	protected.Post("/auth/logout", authHandler.Logout)

	// Order routes
	orders := protected.Group("/orders")
	orders.Post("/", orderHandler.CreateOrder)
	orders.Get("/", orderHandler.GetUserOrders)
	orders.Get("/:id", orderHandler.GetOrder)

	// Trailer owner routes (additional authorization)
	ownerRoutes := protected.Use(middleware.OwnerMiddleware())
	ownerRoutes.Post("/trailers", trailerHandler.CreateTrailer)
	ownerRoutes.Put("/trailers/:id", trailerHandler.UpdateTrailer)
	ownerRoutes.Delete("/trailers/:id", trailerHandler.DeleteTrailer)
	
	// Menu management
	ownerRoutes.Post("/trailers/:id/menu", menuHandler.CreateMenuItem)
	ownerRoutes.Put("/menu/:id", menuHandler.UpdateMenuItem)
	ownerRoutes.Delete("/menu/:id", menuHandler.DeleteMenuItem)
	
	// Order management for trailer owners
	ownerRoutes.Put("/orders/:id/status", orderHandler.UpdateOrderStatus)

	// Start server
	port := cfg.Port
	if port == "" {
		port = "8080"
	}

	log.Printf("Server starting on port %s", port)
	
	// Graceful shutdown
	go func() {
		if err := app.Listen(":" + port); err != nil {
			log.Fatal("Server failed to start:", err)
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