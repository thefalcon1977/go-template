package dto

import "time"

type CreateProfileRequest struct {
    FirstName string `json:"first_name" binding:"required,max=100"`
    LastName  string `json:"last_name" binding:"required,max=100"`
    Bio       string `json:"bio" binding:"omitempty,max=500"`
}

type UpdateProfileRequest struct {
    FirstName *string `json:"first_name,omitempty" binding:"omitempty,max=100"`
    LastName  *string `json:"last_name,omitempty" binding:"omitempty,max=100"`
    Bio       *string `json:"bio,omitempty" binding:"omitempty,max=500"`
}

type ProfileResponse struct {
    FirstName string    `json:"first_name"`
    LastName  string    `json:"last_name"`
    Bio       string    `json:"bio"`
    AvatarURL string    `json:"avatar_url,omitempty"`
    CreatedAt time.Time `json:"created_at"`
    UpdatedAt time.Time `json:"updated_at"`
}