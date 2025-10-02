-- name: GetRatingsForHotelByBanStatus :many
SELECT
    r.id,
    r.user_id,
    r.hotel_id,
    r.rating,
    r.review_text,
    r.created_at,
    u.first_name as first_name,
    u.last_name as last_name,
    u.avatar_url as avatar_url,
    u.vk_id as vk_id,
    CASE
        WHEN f.friend_id IS NOT NULL THEN true
        ELSE false
        END as is_friend
FROM ratings r
         JOIN users u ON u.id = r.user_id
         LEFT JOIN friendships f ON (f.user_id = @current_user_id AND f.friend_id = r.user_id)
WHERE r.hotel_id = @hotel_id AND r.banned = @banned
ORDER BY r.created_at DESC;

-- name: GetFriendRatingsForHotel :many
SELECT
    r.id,
    r.user_id,
    r.hotel_id,
    r.rating,
    r.review_text,
    r.created_at,
    u.first_name as first_name,
    u.last_name as last_name,
    u.avatar_url as avatar_url,
    u.vk_id as vk_id
FROM ratings r
         JOIN users u ON u.id = r.user_id
         INNER JOIN friendships f ON (f.user_id = @current_user_id AND f.friend_id = r.user_id)
WHERE r.hotel_id = @hotel_id AND r.banned = false
ORDER BY r.created_at DESC;

-- name: GetAllRatingsByBanStatus :many
SELECT
    r.id,
    r.user_id,
    r.hotel_id,
    r.rating,
    r.review_text,
    r.created_at,
    u.first_name as first_name,
    u.last_name as last_name,
    u.avatar_url as avatar_url,
    u.vk_id as vk_id,
    CASE
        WHEN f.friend_id IS NOT NULL THEN true
        ELSE false
        END as is_friend
FROM ratings r
         JOIN users u ON u.id = r.user_id
         LEFT JOIN friendships f ON (f.user_id = @current_user_id AND f.friend_id = r.user_id)
WHERE r.banned = @banned
ORDER BY r.created_at DESC;

-- name: BanRating :exec
UPDATE ratings
SET banned = true
WHERE id = @rating_id;

-- name: UnbanRating :exec
UPDATE ratings
SET banned = false
WHERE id = @rating_id;

-- name: CreateRating :one
INSERT INTO ratings (user_id, hotel_id, rating, review_text, created_at, banned)
VALUES (@user_id, @hotel_id, @rating, @review_text, @created_at, false)
RETURNING id;

-- name: RatingExists :one
SELECT EXISTS(
    SELECT 1
    FROM ratings
    WHERE user_id = @user_id AND hotel_id = @hotel_id
) as exists;

-- name: CountRatings :one
SELECT COUNT(*) FROM ratings;
