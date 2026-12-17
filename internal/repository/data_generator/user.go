package datagenerator

import (
	"fmt"
	"time"

	"github.com/thefalcon1977/go-template/db/sqlc"
	"golang.org/x/crypto/bcrypt"
)

const (
	defaultSeedPassword = "Password123!"
	bcryptCost          = bcrypt.DefaultCost
)

// UserSeed holds synthetic create params for a user and optional profile.
type UserSeed struct {
	User    sqlc.CreateUserParams
	Profile sqlc.CreateProfileParams
}

// NewUserSeed builds a unique synthetic user/profile pair for index n.
func NewUserSeed(n int, passwordHash string) UserSeed {
	suffix := fmt.Sprintf("%d-%d", time.Now().UnixNano(), n)
	username := fmt.Sprintf("user_%s", suffix)
	email := fmt.Sprintf("user_%s@example.com", suffix)

	firstName := fmt.Sprintf("First%d", n)
	lastName := fmt.Sprintf("Last%d", n)
	bio := fmt.Sprintf("Synthetic bio for user %d", n)

	return UserSeed{
		User: sqlc.CreateUserParams{
			Username:     username,
			Email:        email,
			PasswordHash: passwordHash,
		},
		Profile: sqlc.CreateProfileParams{
			FirstName: &firstName,
			LastName:  &lastName,
			Bio:       &bio,
		},
	}
}

// HashPassword hashes a plaintext password for seed inserts.
func HashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcryptCost)
	if err != nil {
		return "", fmt.Errorf("hash password: %w", err)
	}
	return string(hash), nil
}

// DefaultPassword returns the plaintext password used by the user generator.
func DefaultPassword() string {
	return defaultSeedPassword
}
