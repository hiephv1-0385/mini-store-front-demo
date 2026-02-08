package utils

import "mini-storefront/backend/internal/models"

// cn returns a copy of string
func Ptr[T any](v T) *T {
	return &v
}

// UserResponse represents a safe user response without password
type UserResponse struct {
	ID          uint    `json:"id"`
	Email       string  `json:"email"`
	Name        *string `json:"name,omitempty"`
	CreatedAt   string  `json:"created_at"`
	LastLoginAt *string `json:"last_login_at,omitempty"`
}

// ToUserResponse converts a User model to UserResponse
func ToUserResponse(user *models.User) UserResponse {
	resp := UserResponse{
		ID:        user.ID,
		Email:     user.Email,
		Name:      user.Name,
		CreatedAt: user.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}

	if user.LastLoginAt != nil {
		lastLogin := user.LastLoginAt.Format("2006-01-02T15:04:05Z07:00")
		resp.LastLoginAt = &lastLogin
	}

	return resp
}
