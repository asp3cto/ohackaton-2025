-- name: Hotels :many
SELECT
    h.id,
    h.name,
    h.description,
    h.location,
    h.created_at,
    h.daily_price,
    COALESCE(ROUND(AVG(r.rating)::numeric, 2), 0)::numeric as overall_rating,
    COALESCE(ROUND(gr.weighted_rating::numeric, 2), 0)::numeric as friends_rating,
    COALESCE(gr.friend_count, 0) as friend_count
FROM hotels h
         LEFT JOIN ratings r ON r.hotel_id = h.id
         CROSS JOIN LATERAL get_hotel_rating(@user_id, h.id, 3, 0.7) AS gr(weighted_rating, friend_count)
GROUP BY h.id, h.name, h.description, h.location, h.created_at, h.daily_price, gr.weighted_rating, gr.friend_count
ORDER BY friends_rating DESC, overall_rating DESC, h.name;

-- name: HotelByID :one
SELECT
    h.id,
    h.name,
    h.description,
    h.location,
    h.created_at,
    h.daily_price,
    COALESCE(ROUND(AVG(r.rating)::numeric, 2), 0)::numeric as overall_rating,
    COALESCE(ROUND(gr.weighted_rating::numeric, 2), 0)::numeric as friends_rating,
    COALESCE(gr.friend_count, 0) as friend_count
FROM hotels h
         LEFT JOIN ratings r ON r.hotel_id = h.id
         CROSS JOIN LATERAL get_hotel_rating(@user_id, h.id, 3, 0.7) AS gr(weighted_rating, friend_count)
WHERE h.id = @hotel_id
GROUP BY h.id, h.name, h.description, h.location, h.created_at, h.daily_price, gr.weighted_rating, gr.friend_count;

-- name: CreateHotel :one
INSERT INTO hotels (name, description, location, daily_price, created_at)
VALUES (@name, @description, @location, @daily_price, @created_at)
RETURNING id;

-- name: DeleteHotel :exec
DELETE FROM hotels WHERE id = @hotel_id;
