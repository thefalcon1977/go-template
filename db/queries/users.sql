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