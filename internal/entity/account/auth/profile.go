package auth

import "time"

type Profile struct {
    UserID    int64     `json:"user_id"`
    FirstName *string   `json:"first_name,omitempty"`
    LastName  *string   `json:"last_name,omitempty"`
    Bio       *string   `json:"bio,omitempty"`

    AvatarKey         *string `json:"-"`
    AvatarContentType *string `json:"-"`
    AvatarSizeBytes   *int64  `json:"-"`

    AvatarURL string    `json:"avatar_url,omitempty"`

    CreatedAt time.Time `json:"created_at"`
    UpdatedAt time.Time `json:"updated_at"`
}