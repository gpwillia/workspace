package services

import (
	"fmt"
	"time"

	"az-food-trailer-temp/backend/internal/models"
	"az-food-trailer-temp/backend/internal/repositories"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

// AuthService handles authentication operations
type AuthService struct {
	userRepo  *repositories.UserRepository
	jwtSecret string
}

// NewAuthService creates a new auth service
func NewAuthService(userRepo *repositories.UserRepository, jwtSecret string) *AuthService {
	return &AuthService{
		userRepo:  userRepo,
		jwtSecret: jwtSecret,
	}
}

// LoginRequest represents login credentials
type LoginRequest struct {
	Username string `json:"username" validate:"required"`
	Password string `json:"password" validate:"required"`
}

// LoginResponse represents login response
type LoginResponse struct {
	User  *models.User `json:"user"`
	Token string       `json:"token"`
}

// RegisterRequest represents registration data
type RegisterRequest struct {
	Username  string `json:"username" validate:"required,min=3,max=50"`
	Email     string `json:"email" validate:"required,email"`
	Password  string `json:"password" validate:"required,min=6"`
	FirstName string `json:"firstName" validate:"required"`
	LastName  string `json:"lastName" validate:"required"`
	Phone     string `json:"phone,omitempty"`
	Role      string `json:"role,omitempty"`
}

// JWTClaims represents JWT token claims
type JWTClaims struct {
	UserID   int    `json:"user_id"`
	Username string `json:"username"`
	Role     string `json:"role"`
	jwt.RegisteredClaims
}

// Login authenticates a user and returns JWT token
func (s *AuthService) Login(req *LoginRequest) (*LoginResponse, error) {
	// Handle test credentials
	if req.Username == "test" && req.Password == "ShamrocK!" {
		// Create or get test user
		testUser, err := s.getOrCreateTestUser()
		if err != nil {
			return nil, fmt.Errorf("failed to create test user: %w", err)
		}

		token, err := s.generateJWT(testUser)
		if err != nil {
			return nil, fmt.Errorf("failed to generate token: %w", err)
		}

		// Remove password hash from response
		testUser.PasswordHash = ""

		return &LoginResponse{
			User:  testUser,
			Token: token,
		}, nil
	}

	// Normal user authentication
	user, err := s.userRepo.GetByUsername(req.Username)
	if err != nil {
		return nil, fmt.Errorf("invalid credentials")
	}

	if !user.IsActive {
		return nil, fmt.Errorf("account is disabled")
	}

	// Check password
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		return nil, fmt.Errorf("invalid credentials")
	}

	// Generate JWT token
	token, err := s.generateJWT(user)
	if err != nil {
		return nil, fmt.Errorf("failed to generate token: %w", err)
	}

	// Remove password hash from response
	user.PasswordHash = ""

	return &LoginResponse{
		User:  user,
		Token: token,
	}, nil
}

// Register creates a new user account
func (s *AuthService) Register(req *RegisterRequest) (*models.User, error) {
	// Check if username already exists
	existingUser, _ := s.userRepo.GetByUsername(req.Username)
	if existingUser != nil {
		return nil, fmt.Errorf("username already exists")
	}

	// Check if email already exists
	if req.Email != "" {
		existingUser, _ = s.userRepo.GetByEmail(req.Email)
		if existingUser != nil {
			return nil, fmt.Errorf("email already exists")
		}
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}

	// Set default role if not provided
	role := req.Role
	if role == "" {
		role = models.RoleSecurityProfessional
	}

	// Validate role
	if role != models.RoleSecurityProfessional && role != models.RoleSupervisor && role != models.RoleAdmin {
		role = models.RoleSecurityProfessional
	}

	// Create user
	user := &models.User{
		Username:     req.Username,
		Email:        req.Email,
		PasswordHash: string(hashedPassword),
		FirstName:    req.FirstName,
		LastName:     req.LastName,
		Phone:        &req.Phone,
		Role:         role,
		IsActive:     true,
	}

	if err := s.userRepo.Create(user); err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	// Remove password hash from response
	user.PasswordHash = ""

	return user, nil
}

// ValidateToken validates a JWT token and returns user claims
func (s *AuthService) ValidateToken(tokenString string) (*JWTClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &JWTClaims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(s.jwtSecret), nil
	})

	if err != nil {
		return nil, fmt.Errorf("invalid token: %w", err)
	}

	if claims, ok := token.Claims.(*JWTClaims); ok && token.Valid {
		return claims, nil
	}

	return nil, fmt.Errorf("invalid token claims")
}

// GetUserFromToken retrieves user information from JWT token
func (s *AuthService) GetUserFromToken(tokenString string) (*models.User, error) {
	claims, err := s.ValidateToken(tokenString)
	if err != nil {
		return nil, err
	}

	user, err := s.userRepo.GetByID(claims.UserID)
	if err != nil {
		return nil, fmt.Errorf("user not found: %w", err)
	}

	if !user.IsActive {
		return nil, fmt.Errorf("account is disabled")
	}

	// Remove password hash from response
	user.PasswordHash = ""

	return user, nil
}

// generateJWT creates a new JWT token for the user
func (s *AuthService) generateJWT(user *models.User) (string, error) {
	claims := &JWTClaims{
		UserID:   user.ID,
		Username: user.Username,
		Role:     user.Role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)), // 24 hours
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
			Issuer:    "food-trailer-inspection-api",
			Subject:   fmt.Sprintf("user-%d", user.ID),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(s.jwtSecret))
	if err != nil {
		return "", fmt.Errorf("failed to sign token: %w", err)
	}

	return tokenString, nil
}

// getOrCreateTestUser creates or retrieves the test user for development
func (s *AuthService) getOrCreateTestUser() (*models.User, error) {
	// Try to get existing test user
	testUser, err := s.userRepo.GetByUsername("test")
	if err == nil {
		return testUser, nil
	}

	// Create test user if it doesn't exist
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte("ShamrocK!"), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("failed to hash test password: %w", err)
	}

	testUser = &models.User{
		Username:     "test",
		Email:        "test@foodtrailer.com",
		PasswordHash: string(hashedPassword),
		FirstName:    "Test",
		LastName:     "Security Professional",
		Role:         models.RoleSecurityProfessional,
		IsActive:     true,
	}

	if err := s.userRepo.Create(testUser); err != nil {
		return nil, fmt.Errorf("failed to create test user: %w", err)
	}

	return testUser, nil
}
