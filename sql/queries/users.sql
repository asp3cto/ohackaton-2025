-- name: GetAllUsers :many
SELECT id, username, email, created_at
FROM users
ORDER BY created_at DESC;
