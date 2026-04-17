package dto

import "time"

type CreateUserRequest struct {
	Email           string  `json:"email" validate:"required,email"`
	Password        string  `json:"password" validate:"required,min=8"`
	EndDateOfAccess string  `json:"end_date_of_access" validate:"required,date_format"`
	RoleIDs         []int64 `json:"role_ids,omitempty"`
}
type UpdateUserRequest struct {
	Email           *string `json:"email,omitempty" validate:"omitempty,email"`
	EndDateOfAccess *string `json:"end_date_of_access,omitempty" validate:"omitempty,date_format"`
	Password        *string `json:"password,omitempty" validate:"omitempty,min=8"`
}

type ToggleStatusRequest struct {
	Active bool `json:"active" validate:"required"`
}

type LoginRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

type RefreshRequest struct {
	RefreshToken string `json:"refresh_token" validate:"required"`
}

type LoginResponse struct {
	AccessToken  string    `json:"access_token"`
	RefreshToken string    `json:"refresh_token"`
	ExpiresAt    time.Time `json:"expires_at"`
	TokenType    string    `json:"token_type"`
}

type UserResponse struct {
	ID              int64     `json:"id"`
	Email           string    `json:"email"`
	EndDateOfAccess time.Time `json:"end_date_of_access"`
	IsActive        bool      `json:"is_active"`
	Roles           []RoleDTO `json:"roles"`
}

type AssignRoleRequest struct {
	UserId int64 `json:"user_id" validate:"required"`
	RoleId int64 `json:"role_id" validate:"required"`
}

type RoleDTO struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}
