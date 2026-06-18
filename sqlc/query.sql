-- query.sql

-- name: GetUsers :many
SELECT * FROM users;

-- name: GetPostsByUserID :many
SELECT * FROM posts WHERE user_id = $1;

-- name: GetPostsByUserIDs :many
SELECT * FROM posts WHERE user_id = ANY($1::int[]);