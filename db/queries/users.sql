-- name: GetUserByID :one
SELECT
    id,
    username,
    email,
    password_hash,
    is_active,
    created_at,
    updated_at
FROM users
WHERE id = $1;

-- name: GetUserByEmail :one
SELECT
    id,
    username,
    email,
    password_hash,
    is_active,
    created_at,
    updated_at
FROM users
WHERE email = $1;

-- name: CreateUser :one
INSERT INTO users (
    username,
    email,
    password_hash
)
VALUES ($1, $2, $3)
RETURNING *;

-- name: ListUsers :many
SELECT
    id,
    username,
    email,
    is_active,
    created_at,
    updated_at
FROM users
ORDER BY id DESC
LIMIT $1 OFFSET $2;

-- name: UpdateUser :one
UPDATE users
SET
    username = $2,
    email = $3,
    updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: DeleteUser :execrows
DELETE FROM users
WHERE id = $1;