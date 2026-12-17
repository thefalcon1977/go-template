package datagenerator

import (
	"context"
	"fmt"

	"github.com/thefalcon1977/go-template/db/sqlc"
)

// GenerateUsers inserts limit synthetic users with profiles.
func GenerateUsers(ctx context.Context, queries *sqlc.Queries, limit int) (int, error) {
	if queries == nil {
		return 0, fmt.Errorf("queries is required")
	}
	if limit <= 0 {
		return 0, fmt.Errorf("limit must be positive, got %d", limit)
	}

	passwordHash, err := HashPassword(DefaultPassword())
	if err != nil {
		return 0, err
	}

	created := 0
	for i := 1; i <= limit; i++ {
		seed := NewUserSeed(i, passwordHash)

		user, err := queries.CreateUser(ctx, seed.User)
		if err != nil {
			return created, fmt.Errorf("create user %d: %w", i, err)
		}

		seed.Profile.UserID = user.ID
		if _, err := queries.CreateProfile(ctx, seed.Profile); err != nil {
			return created, fmt.Errorf("create profile for user %d (id=%d): %w", i, user.ID, err)
		}

		created++
	}

	return created, nil
}
