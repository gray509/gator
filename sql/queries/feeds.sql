-- name: AddFeed :one
INSERT INTO feeds (id, created_at, updated_at, name, url, user_id)
VALUES (
    $1,
    $2,
    $3,
    $4,
    $5,
    $6
)
RETURNING *;

-- name: ListFeedUserName :many
SELECT users.name as user_name, feeds.url as feed_url, feeds.name as feed_name
from users INNER JOIN feeds ON users.id = feeds.user_id;

-- name: GetFeedOnUrl :one
SELECT id
from feeds
where url = $1;