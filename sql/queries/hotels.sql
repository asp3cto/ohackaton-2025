-- name: Hotels :many
SELECT
    h.id,
    h.name,
    h.description,
    h.location,
    h.created_at,
    h.daily_price,
    COALESCE(ROUND(AVG(r.rating)::numeric, 2), 0)::numeric as overall_rating,
    COALESCE(ROUND(rec.weighted_rating::numeric, 2), 0)::numeric as friends_rating,
    COALESCE(rec.friend_count, 0) as friend_count
FROM hotels h
         LEFT JOIN ratings r ON r.hotel_id = h.id
         LEFT JOIN recommendations rec ON rec.hotel_id = h.id AND rec.user_id = @user_id
--          CROSS JOIN LATERAL get_hotel_rating(@user_id, h.id, 3, 0.7) AS gr(weighted_rating, friend_count)
WHERE r.banned = false
GROUP BY h.id, h.name, h.description, h.location, h.created_at, h.daily_price, rec.weighted_rating, rec.friend_count
ORDER BY friends_rating DESC, overall_rating DESC, h.name;

-- name: RandomHotelIDs :many
SELECT id FROM hotels ORDER BY random();

-- name: HotelByID :one
SELECT
    h.id,
    h.name,
    h.description,
    h.location,
    h.created_at,
    h.daily_price,
    COALESCE(ROUND(AVG(r.rating)::numeric, 2), 0)::numeric as overall_rating,
    COALESCE(ROUND(rec.weighted_rating::numeric, 2), 0)::numeric as friends_rating,
    COALESCE(rec.friend_count, 0) as friend_count
FROM hotels h
         LEFT JOIN ratings r ON r.hotel_id = h.id
         LEFT JOIN recommendations rec ON rec.hotel_id = h.id AND rec.user_id = @user_id
WHERE h.id = @hotel_id AND r.banned = false
GROUP BY h.id, h.name, h.description, h.location, h.created_at, h.daily_price, rec.weighted_rating, rec.friend_count;

-- name: CreateHotel :one
INSERT INTO hotels (name, description, location, daily_price, created_at)
VALUES (@name, @description, @location, @daily_price, @created_at)
RETURNING id;

-- name: DeleteHotel :exec
DELETE FROM hotels WHERE id = @hotel_id;

-- name: CalculateUserRecommendations :exec
SELECT update_user_recommendations(@user_id, @max_depth, @base_weight, @max_limit);

-- name: GetUserRecommendations :many
SELECT
    r.position,
    h.id,
    h.name,
    h.description,
    h.location,
    h.created_at,
    h.daily_price,
    r.weighted_rating as friends_rating,
    r.friend_count,
    r.own_rating,
    COALESCE(ROUND(AVG(rat.rating)::numeric, 2), 0)::numeric as overall_rating
FROM recommendations r
         JOIN hotels h ON h.id = r.hotel_id
         LEFT JOIN ratings rat ON rat.hotel_id = h.id
WHERE r.user_id = @user_id
GROUP BY r.position, h.id, h.name, h.description, h.location, h.created_at, h.daily_price, r.weighted_rating, r.friend_count, r.own_rating
ORDER BY r.position
LIMIT @max_limit;

-- name: GetUserRecommendationsByRating :many
SELECT
    h.id,
    h.name,
    h.description,
    h.location,
    h.created_at,
    h.daily_price,
    COALESCE(ROUND(gr.weighted_rating::numeric, 2), 0)::numeric as friends_rating,
    COALESCE(gr.friend_count, 0) as friend_count,
    COALESCE(ROUND(AVG(r.rating)::numeric, 2), 0)::numeric as overall_rating
FROM hotels h
         CROSS JOIN LATERAL get_hotel_rating(@user_id, h.id, @max_depth, @base_weight) AS gr(weighted_rating, friend_count)
         LEFT JOIN ratings r ON r.hotel_id = h.id
WHERE gr.friend_count > 0
GROUP BY h.id, h.name, h.description, h.location, h.created_at, h.daily_price, gr.weighted_rating, gr.friend_count
ORDER BY friends_rating DESC, overall_rating DESC, h.name
LIMIT @max_limit;

-- name: CountHotels :one
SELECT COUNT(*) FROM hotels;
