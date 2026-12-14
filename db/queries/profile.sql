-- name: GetProfileByUserID :one
SELECT
    user_id,
    first_name,
    last_name,
    bio,
    avatar_key,
    avatar_content_type,
    avatar_size_bytes,
    created_at,
    updated_at
FROM profiles
WHERE user_id = $1;

-- name: CreateProfile :one
INSERT INTO profiles (
    user_id,
    first_name,
    last_name,
    bio
)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: UpdateProfile :one
UPDATE profiles
SET
    first_name = $2,
    last_name = $3,
    bio = $4,
    updated_at = NOW()
WHERE user_id = $1
RETURNING *;

-- name: UpdateProfileAvatar :one
UPDATE profiles
SET
    avatar_key = $2,
    avatar_content_type = $3,
    avatar_size_bytes = $4,
    updated_at = NOW()
WHERE user_id = $1
RETURNING *;

-- name: DeleteProfile :execrows
DELETE FROM profiles
WHERE user_id = $1;