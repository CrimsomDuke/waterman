package dtos

import (
	"time"

	"github.com/google/uuid"
)

// CreateUserRequest is the payload used by admins to create a new user.
type CreateUserRequest struct {
	Username  string `json:"username"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Password  string `json:"password"`
	RoleName  string `json:"role_name"`
}

// UpdateUserRequest is the payload used by admins to update a user profile.
type UpdateUserRequest struct {
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
}

// UserResponse exposes user data without sensitive fields (e.g. password hash).
type UserResponse struct {
	ID            uuid.UUID  `json:"id"`
	Username      string     `json:"username"`
	FirstName     string     `json:"first_name"`
	LastName      string     `json:"last_name"`
	RoleName      string     `json:"role_name"`
	CreationDate  time.Time  `json:"creation_date"`
	LastLoginDate *time.Time `json:"last_login_date"`
}
