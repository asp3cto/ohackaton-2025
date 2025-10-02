-- name: GetAllUsers :many
SELECT id, first_name, last_name, created_at
FROM users
ORDER BY created_at DESC;

-- name: UserIDByVKID :one
SELECT id
FROM users
WHERE vk_id = @vk_id;

-- name: CreateUser :one
INSERT INTO users (first_name, last_name, created_at, vk_id, encrypted_vk_token, nonce, avatar_url)
VALUES (@first_name, @last_name, @created_at, @vk_id, @encrypted_vk_token, @nonce, @avatar_url)
RETURNING id;

-- name: UpdateVKCreds :exec
UPDATE users
SET encrypted_vk_token = @encrypted_vk_token, nonce = @nonce
WHERE id = @id;

-- name: VKCredsByUserID :one
SELECT vk_id, encrypted_vk_token, nonce
FROM users
WHERE id = @id;

-- name: CreateMockUser :exec
INSERT INTO users (first_name, last_name, created_at, vk_id, avatar_url) VALUES (@first_name, @last_name, @created_at, @vk_id, @avatar_url);

-- name: UserExistsByVKID :one
SELECT EXISTS(SELECT 1 FROM users WHERE vk_id = @vk_id) AS exists;

-- name: CountUsers :one
SELECT COUNT(*) FROM users;