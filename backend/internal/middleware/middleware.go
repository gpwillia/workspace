package middleware

import (
	"net/http"
	"strings"

	"az-food-trailer-temp/backend/internal/models"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
)

// AuthMiddleware validates JWT tokens
func AuthMiddleware(jwtSecret string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		// Get Authorization header
		authHeader := c.Get("Authorization")
		if authHeader == "" {
			return c.Status(http.StatusUnauthorized).JSON(models.APIError{
				Success: false,
				Error: models.ErrorDetails{
					Code:    "UNAUTHORIZED",
					Message: "Authorization header is required",
				},
			})
		}

		// Check if it's a Bearer token
		tokenString := strings.TrimPrefix(authHeader, "Bearer ")
		if tokenString == authHeader {
			return c.Status(http.StatusUnauthorized).JSON(models.APIError{
				Success: false,
				Error: models.ErrorDetails{
					Code:    "INVALID_TOKEN_FORMAT",
					Message: "Token must be in Bearer format",
				},
			})
		}

		// Parse and validate the token
		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			// Ensure the token is using HMAC signing method
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fiber.NewError(http.StatusUnauthorized, "Invalid signing method")
			}
			return []byte(jwtSecret), nil
		})

		if err != nil || !token.Valid {
			return c.Status(http.StatusUnauthorized).JSON(models.APIError{
				Success: false,
				Error: models.ErrorDetails{
					Code:    "INVALID_TOKEN",
					Message: "Invalid or expired token",
				},
			})
		}

		// Extract claims
		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			return c.Status(http.StatusUnauthorized).JSON(models.APIError{
				Success: false,
				Error: models.ErrorDetails{
					Code:    "INVALID_CLAIMS",
					Message: "Invalid token claims",
				},
			})
		}

		// Store user information in context
		c.Locals("userID", int(claims["user_id"].(float64)))
		c.Locals("userEmail", claims["email"].(string))
		c.Locals("userRole", claims["role"].(string))

		return c.Next()
	}
}

// OwnerMiddleware ensures the user has owner or admin role
func OwnerMiddleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		role := c.Locals("userRole")
		if role == nil {
			return c.Status(http.StatusUnauthorized).JSON(models.APIError{
				Success: false,
				Error: models.ErrorDetails{
					Code:    "UNAUTHORIZED",
					Message: "Authentication required",
				},
			})
		}

		userRole, ok := role.(string)
		if !ok || (userRole != models.RoleOwner && userRole != models.RoleAdmin) {
			return c.Status(http.StatusForbidden).JSON(models.APIError{
				Success: false,
				Error: models.ErrorDetails{
					Code:    "FORBIDDEN",
					Message: "Owner or admin role required",
				},
			})
		}

		return c.Next()
	}
}

// AdminMiddleware ensures the user has admin role
func AdminMiddleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		role := c.Locals("userRole")
		if role == nil {
			return c.Status(http.StatusUnauthorized).JSON(models.APIError{
				Success: false,
				Error: models.ErrorDetails{
					Code:    "UNAUTHORIZED",
					Message: "Authentication required",
				},
			})
		}

		userRole, ok := role.(string)
		if !ok || userRole != models.RoleAdmin {
			return c.Status(http.StatusForbidden).JSON(models.APIError{
				Success: false,
				Error: models.ErrorDetails{
					Code:    "FORBIDDEN",
					Message: "Admin role required",
				},
			})
		}

		return c.Next()
	}
}

// ErrorHandler handles application errors
func ErrorHandler(c *fiber.Ctx, err error) error {
	// Default error
	code := http.StatusInternalServerError
	message := "Internal Server Error"

	// Check if it's a Fiber error
	if e, ok := err.(*fiber.Error); ok {
		code = e.Code
		message = e.Message
	}

	// Return error response
	return c.Status(code).JSON(models.APIError{
		Success: false,
		Error: models.ErrorDetails{
			Code:    getErrorCode(code),
			Message: message,
		},
	})
}

// getErrorCode returns a string error code based on HTTP status code
func getErrorCode(statusCode int) string {
	switch statusCode {
	case http.StatusBadRequest:
		return "BAD_REQUEST"
	case http.StatusUnauthorized:
		return "UNAUTHORIZED"
	case http.StatusForbidden:
		return "FORBIDDEN"
	case http.StatusNotFound:
		return "NOT_FOUND"
	case http.StatusConflict:
		return "CONFLICT"
	case http.StatusUnprocessableEntity:
		return "VALIDATION_ERROR"
	case http.StatusTooManyRequests:
		return "RATE_LIMITED"
	default:
		return "INTERNAL_ERROR"
	}
}

// GetUserID extracts user ID from context
func GetUserID(c *fiber.Ctx) (int, bool) {
	userID := c.Locals("userID")
	if userID == nil {
		return 0, false
	}
	
	id, ok := userID.(int)
	return id, ok
}

// GetUserEmail extracts user email from context
func GetUserEmail(c *fiber.Ctx) (string, bool) {
	email := c.Locals("userEmail")
	if email == nil {
		return "", false
	}
	
	userEmail, ok := email.(string)
	return userEmail, ok
}

// GetUserRole extracts user role from context
func GetUserRole(c *fiber.Ctx) (string, bool) {
	role := c.Locals("userRole")
	if role == nil {
		return "", false
	}
	
	userRole, ok := role.(string)
	return userRole, ok
}