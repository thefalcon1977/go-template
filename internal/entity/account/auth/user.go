package auth

import "time"

// User represents the application's user domain model.
type User struct {
    ID        int64
    Username  string
    Email     string
    IsActive  bool
    CreatedAt time.Time
    UpdatedAt time.Time
}