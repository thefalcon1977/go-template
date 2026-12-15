package response

import "time"

type ProfileResponse struct {
    FirstName string    `json:"first_name"`
    LastName  string    `json:"last_name"`
    Bio       string    `json:"bio"`
    AvatarURL string    `json:"avatar_url,omitempty"`
    CreatedAt time.Time `json:"created_at"`
    UpdatedAt time.Time `json:"updated_at"`
}