package services

import (
	"fmt"

	"az-food-trailer-temp/backend/internal/models"
	"az-food-trailer-temp/backend/internal/repositories"
)

// UserService handles user-related business logic
type UserService struct {
	userRepo *repositories.UserRepository
}

// NewUserService creates a new user service
func NewUserService(userRepo *repositories.UserRepository) *UserService {
	return &UserService{
		userRepo: userRepo,
	}
}

// GetUser retrieves a user by ID
func (s *UserService) GetUser(id int) (*models.User, error) {
	user, err := s.userRepo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	// Remove password hash from response
	user.PasswordHash = ""

	return user, nil
}

// GetUserByUsername retrieves a user by username
func (s *UserService) GetUserByUsername(username string) (*models.User, error) {
	user, err := s.userRepo.GetByUsername(username)
	if err != nil {
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	// Remove password hash from response
	user.PasswordHash = ""

	return user, nil
}

// ListUsers retrieves all users with pagination
func (s *UserService) ListUsers(limit, offset int) ([]models.User, error) {
	users, err := s.userRepo.List(limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to list users: %w", err)
	}

	// Remove password hashes from response
	for i := range users {
		users[i].PasswordHash = ""
	}

	return users, nil
}

// UpdateUser updates user information
func (s *UserService) UpdateUser(user *models.User) error {
	if err := s.userRepo.Update(user); err != nil {
		return fmt.Errorf("failed to update user: %w", err)
	}

	return nil
}

// DeactivateUser soft deletes a user
func (s *UserService) DeactivateUser(id int) error {
	if err := s.userRepo.Delete(id); err != nil {
		return fmt.Errorf("failed to deactivate user: %w", err)
	}

	return nil
}

// GetUserStats returns user statistics
func (s *UserService) GetUserStats() (*UserStats, error) {
	totalUsers, err := s.userRepo.Count()
	if err != nil {
		return nil, fmt.Errorf("failed to count users: %w", err)
	}

	return &UserStats{
		TotalUsers: totalUsers,
	}, nil
}

// UserStats represents user statistics
type UserStats struct {
	TotalUsers int `json:"totalUsers"`
}
