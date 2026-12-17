-- name: GetUserCredentialsByEmail :one
SELECT
    id,
    email,
    password_hash,
    is_active
FROM users
WHERE email = $1;

-- name: CreateUser :one
INSERT INTO users (
    username,
    email,
    password_hash
)
VALUES ($1, $2, $3)
RETURNING
    id,
    username,
    email,
    is_active,
    created_at,
    updated_at;

-- name: GetUserByID :one
SELECT
    u.id,
    u.username,
    u.email,
    u.is_active,
    u.created_at,
    u.updated_at,
    p.user_id AS profile_user_id,
    p.first_name,
    p.last_name,
    p.bio,
    p.avatar_key,
    p.avatar_content_type,
    p.avatar_size_bytes,
    p.created_at AS profile_created_at,
    p.updated_at AS profile_updated_at
FROM users u
LEFT JOIN profiles p ON p.user_id = u.id
WHERE u.id = $1;


-- name: GetUserList :many
SELECT
    u.id,
    u.username,
    u.email,
    u.is_active,
    u.created_at,
    u.updated_at
FROM users u
ORDER BY u.id DESC
LIMIT $1 OFFSET $2;