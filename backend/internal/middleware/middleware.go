package middleware

import (
	"strings"

	"az-food-trailer-temp/backend/internal/models"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
)

// ErrorHandler handles all errors in a consistent format
func ErrorHandler(c *fiber.Ctx, err error) error {
	code := fiber.StatusInternalServerError

	// Retrieve the custom status code if it's a *fiber.Error
	if e, ok := err.(*fiber.Error); ok {
		code = e.Code
	}

	// Send custom error page
	return c.Status(code).JSON(fiber.Map{
		"error":   "Internal Server Error",
		"message": err.Error(),
		"status":  code,
	})
}

// JWTMiddleware validates JWT tokens
func JWTMiddleware(jwtSecret string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		authHeader := c.Get("Authorization")
		if authHeader == "" {
			return c.Status(fiber.StatusUnauthorized).JSON(models.APIError{
				Success: false,
				Error: models.ErrorDetails{
					Code:    "MISSING_TOKEN",
					Message: "Authorization header is required",
				},
			})
		}

		// Extract Bearer token
		tokenParts := strings.Split(authHeader, " ")
		if len(tokenParts) != 2 || tokenParts[0] != "Bearer" {
			return c.Status(fiber.StatusUnauthorized).JSON(models.APIError{
				Success: false,
				Error: models.ErrorDetails{
					Code:    "INVALID_TOKEN_FORMAT",
					Message: "Authorization header must be in format: Bearer <token>",
				},
			})
		}

		tokenString := tokenParts[1]

		// Parse and validate token
		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			// Make sure the signing method is what we expect
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fiber.NewError(fiber.StatusUnauthorized, "Invalid signing method")
			}
			return []byte(jwtSecret), nil
		})

		if err != nil || !token.Valid {
			return c.Status(fiber.StatusUnauthorized).JSON(models.APIError{
				Success: false,
				Error: models.ErrorDetails{
					Code:    "INVALID_TOKEN",
					Message: "Invalid or expired token",
				},
			})
		}

		// Extract claims
		if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
			// Store user info in context
			c.Locals("userID", int(claims["user_id"].(float64)))
			c.Locals("username", claims["username"])
			c.Locals("role", claims["role"])
		} else {
			return c.Status(fiber.StatusUnauthorized).JSON(models.APIError{
				Success: false,
				Error: models.ErrorDetails{
					Code:    "INVALID_CLAIMS",
					Message: "Invalid token claims",
				},
			})
		}

		return c.Next()
	}
}

// RequireRole middleware ensures the user has the required role
func RequireRole(role string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		userRole := c.Locals("role")
		if userRole != role {
			return c.Status(fiber.StatusForbidden).JSON(models.APIError{
				Success: false,
				Error: models.ErrorDetails{
					Code:    "INSUFFICIENT_PERMISSIONS",
					Message: "Insufficient permissions for this action",
				},
			})
		}
		return c.Next()
	}
}

// GetUserID extracts user ID from JWT token context
func GetUserID(c *fiber.Ctx) int {
	userID, ok := c.Locals("userID").(int)
	if !ok {
		return 0
	}
	return userID
}

// GetUsername extracts username from JWT token context
func GetUsername(c *fiber.Ctx) string {
	username, ok := c.Locals("username").(string)
	if !ok {
		return ""
	}
	return username
}

// GetUserRole extracts user role from JWT token context
func GetUserRole(c *fiber.Ctx) string {
	role, ok := c.Locals("role").(string)
	if !ok {
		return ""
	}
	return role
}
