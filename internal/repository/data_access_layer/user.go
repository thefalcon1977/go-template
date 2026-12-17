
package dataaccesslayer

import (
	"context"

	"github.com/thefalcon1977/go-template/db/sqlc"
	"github.com/thefalcon1977/go-template/internal/entity/account/auth"
)

type UserRepository struct {
	queries *sqlc.Queries
}

func NewUserRepository(queries *sqlc.Queries) *UserRepository {
	return &UserRepository{
		queries: queries,
	}
}

func (r *UserRepository) GetUserByID(
	ctx context.Context,
	id int64,
) (*auth.User, error) {
	user, err := r.queries.GetUserByID(ctx, id)
	if err != nil {
		return nil, err
	}

	result := &auth.User{
		ID:        user.ID,
		Username:  user.Username,
		Email:     user.Email,
		IsActive:  user.IsActive,
		CreatedAt: user.CreatedAt.Time,
		UpdatedAt: user.UpdatedAt.Time,
	}

	if user.ProfileUserID != nil {
		result.Profile = &auth.Profile{
			UserID:            *user.ProfileUserID,
			FirstName:         user.FirstName,
			LastName:          user.LastName,
			Bio:               user.Bio,
			AvatarKey:         user.AvatarKey,
			AvatarContentType: user.AvatarContentType,
			AvatarSizeBytes:   user.AvatarSizeBytes,
		}
	}

	return result, nil
}


func (r *UserRepository) GetUserList(
	ctx context.Context,
	limit int32,
	offset int32,
) ([]*auth.User, error) {
	users, err := r.queries.GetUserList(ctx, sqlc.GetUserListParams{
		Limit:  limit,
		Offset: offset,
	})
	if err != nil {
		return nil, err
	}

	result := make([]*auth.User, len(users))
	for i, user := range users {
		result[i] = &auth.User{
			ID:        user.ID,
			Username:  user.Username,
			Email:     user.Email,
			IsActive:  user.IsActive,
			CreatedAt: user.CreatedAt.Time,
			UpdatedAt: user.UpdatedAt.Time,
		}
	}

	return result, nil
}