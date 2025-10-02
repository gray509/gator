-- name: CreateUser :one
INSERT INTO users (id, created_at, updated_at, name)
VALUES (
    $1,
    $2,
    $3,
    $4
)
RETURNING *;

-- name: GetUsers :many
SELECT name
FROM users;

-- name: ResetUserTable :exec
DELETE FROM users;


-- name: GetUser :one
SELECT * From users WHERE name = $1;
