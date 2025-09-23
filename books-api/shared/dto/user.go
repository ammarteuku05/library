package dto

import (
	"time"
)

// RegisterUser represents user registration data
// @Description User registration data structure
type RegisterUser struct {
	FullName string `json:"full_name" example:"John Doe" description:"User full name" validate:"required"`
	Password string `json:"password" example:"securePassword123" description:"User password" validate:"required,min=6"`
	Email    string `json:"email" example:"john.doe@example.com" description:"User email address" validate:"required,email"`
	Role     string `json:"role" example:"user" description:"User role" validate:"required,oneof=admin user"`
}

// LoginUser represents user login credentials
// @Description User login credentials structure
type LoginUser struct {
	Password string `json:"password" example:"securePassword123" description:"User password" validate:"required"`
	Email    string `json:"email" example:"john.doe@example.com" description:"User email address" validate:"required,email"`
}

// UserResponse represents user data in API responses
// @Description User data structure for API responses
type UserResponse struct {
	Id        string    `json:"id" example:"123e4567-e89b-12d3-a456-426614174000" description:"User ID"`
	Email     string    `json:"email" example:"john.doe@example.com" description:"User email"`
	FullName  string    `json:"full_name" example:"John Doe" description:"User full name"`
	CreatedAt time.Time `json:"created_at" example:"2023-01-01T00:00:00Z" description:"User creation timestamp"`
	UpdatedAt time.Time `json:"updated_at" example:"2023-01-01T00:00:00Z" description:"User last update timestamp"`
}
