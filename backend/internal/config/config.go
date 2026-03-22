package config

import (
	"os"
	"strings"

	"github.com/joho/godotenv"
)

// Config holds all configuration for the application
type Config struct {
	Port        string
	Environment string

	// Database
	DatabaseURL string

	// Redis
	RedisURL string

	// JWT
	JWTSecret string
	JWTExpiry string

	// CORS
	CORSOrigins string

	// File Upload
	MaxFileSize string
	UploadPath  string

	// External APIs
	MapsAPIKey string

	// Email
	SMTPHost     string
	SMTPPort     string
	SMTPUser     string
	SMTPPassword string
	FromEmail    string

	// AWS (for production)
	AWSAccessKeyID         string
	AWSSecretAccessKey     string
	AWSRegion              string
	AWSS3Bucket            string
	AWSRDSEndpoint         string
	AWSElastiCacheEndpoint string

	// Monitoring
	SentryDSN       string
	GAMeasurementID string
}

// Load reads and parses the environment configuration
func Load() *Config {
	// Load .env file if it exists
	godotenv.Load()

	return &Config{
		Port:        getEnv("PORT", "8080"),
		Environment: getEnv("GO_ENV", "development"),

		// Database
		DatabaseURL: getEnv("DATABASE_URL", "postgresql://postgres:dev123@localhost:5433/food_trailer_db?sslmode=disable"),

		// Redis
		RedisURL: getRedisURL(),

		// JWT
		JWTSecret: getEnv("JWT_SECRET", "your-super-secret-jwt-key-change-in-production"),
		JWTExpiry: getEnv("JWT_EXPIRY", "24h"),

		// CORS
		CORSOrigins: getEnv("CORS_ORIGINS", "http://localhost:5173,http://localhost:5174,http://localhost:5175,http://localhost:3000,https://az-food-trailer-demo.com,https://www.az-food-trailer-demo.com"),

		// File Upload
		MaxFileSize: getEnv("MAX_FILE_SIZE", "10485760"), // 10MB
		UploadPath:  getEnv("UPLOAD_PATH", "./uploads"),

		// External APIs
		MapsAPIKey: getEnv("MAPS_API_KEY", ""),

		// Email
		SMTPHost:     getEnv("SMTP_HOST", ""),
		SMTPPort:     getEnv("SMTP_PORT", "587"),
		SMTPUser:     getEnv("SMTP_USER", ""),
		SMTPPassword: getEnv("SMTP_PASSWORD", ""),
		FromEmail:    getEnv("FROM_EMAIL", "noreply@foodtrailer.com"),

		// AWS
		AWSAccessKeyID:         getEnv("AWS_ACCESS_KEY_ID", ""),
		AWSSecretAccessKey:     getEnv("AWS_SECRET_ACCESS_KEY", ""),
		AWSRegion:              getEnv("AWS_REGION", "us-west-2"),
		AWSS3Bucket:            getEnv("AWS_S3_BUCKET", "az-food-trailer-storage"),
		AWSRDSEndpoint:         getEnv("AWS_RDS_ENDPOINT", ""),
		AWSElastiCacheEndpoint: getEnv("AWS_ELASTICACHE_ENDPOINT", ""),

		// Monitoring
		SentryDSN:       getEnv("SENTRY_DSN", ""),
		GAMeasurementID: getEnv("GA_MEASUREMENT_ID", ""),
	}
}

// IsDevelopment returns true if the app is running in development mode
func (c *Config) IsDevelopment() bool {
	return c.Environment == "development"
}

// IsProduction returns true if the app is running in production mode
func (c *Config) IsProduction() bool {
	return c.Environment == "production"
}

// GetCORSOrigins returns CORS origins as a slice
func (c *Config) GetCORSOrigins() []string {
	if c.CORSOrigins == "" {
		return []string{"*"}
	}
	return strings.Split(c.CORSOrigins, ",")
}

// getEnv gets an environment variable with a default fallback
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// getRedisURL constructs Redis URL from individual components or returns full URL
func getRedisURL() string {
	// Check if full Redis URL is provided
	if url := os.Getenv("REDIS_URL"); url != "" {
		return url
	}

	// Construct from individual components
	host := getEnv("REDIS_HOST", "localhost")
	port := getEnv("REDIS_PORT", "6379")
	password := getEnv("REDIS_PASSWORD", "")

	if password != "" {
		return "redis://:" + password + "@" + host + ":" + port
	}

	return "redis://" + host + ":" + port
}
