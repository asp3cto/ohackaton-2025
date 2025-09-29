-- +goose Up
-- Оптимизированные функции для расчета взвешенных рекомендаций

-- Упрощенная функция получения друзей с весами
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION get_friends_with_weights(
    p_user_id INTEGER,
    p_max_depth INTEGER DEFAULT 3,
    p_base_weight DECIMAL DEFAULT 0.7
)
RETURNS TABLE(
    friend_id INTEGER,
    weight DECIMAL
) AS $$
BEGIN
    RETURN QUERY
    WITH RECURSIVE friend_network AS (
        -- Прямые друзья
        SELECT f.friend_id, p_base_weight as weight, 1 as depth
        FROM friendships f
        WHERE f.user_id = p_user_id

        UNION ALL

        -- Друзья друзей
        SELECT f.friend_id, fn.weight * p_base_weight, fn.depth + 1
        FROM friend_network fn
        JOIN friendships f ON f.user_id = fn.friend_id
        WHERE fn.depth < p_max_depth
    )
    SELECT fn.friend_id, fn.weight
    FROM friend_network fn
    WHERE fn.friend_id != p_user_id;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

-- Упрощенная функция расчета взвешенной оценки
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION get_hotel_rating(
    p_user_id INTEGER,
    p_hotel_id INTEGER,
    p_max_depth INTEGER DEFAULT 3,
    p_base_weight DECIMAL DEFAULT 0.7
)
RETURNS TABLE(
    weighted_rating DECIMAL,
    friend_count INTEGER
) AS $$
BEGIN
    RETURN QUERY
    SELECT
        CASE
            WHEN SUM(fw.weight) > 0 THEN SUM(r.rating * fw.weight) / SUM(fw.weight)
            ELSE NULL
        END as weighted_rating,
        COUNT(*)::INTEGER as friend_count
    FROM get_friends_with_weights(p_user_id, p_max_depth, p_base_weight) fw
    JOIN ratings r ON r.user_id = fw.friend_id
    WHERE r.hotel_id = p_hotel_id;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

-- Упрощенная функция рекомендаций
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION get_recommendations(
    p_user_id INTEGER,
    p_max_depth INTEGER DEFAULT 3,
    p_base_weight DECIMAL DEFAULT 0.7,
    p_limit INTEGER DEFAULT 10
)
RETURNS TABLE(
    hotel_id INTEGER,
--     hotel_name VARCHAR,
    rating DECIMAL,
    friend_count INTEGER,
    own_rating DECIMAL
) AS $$
BEGIN
    RETURN QUERY
    SELECT
        h.id,
--         h.name,
        gr.weighted_rating,
        gr.friend_count,
        u_rating.rating::DECIMAL
    FROM hotels h
    CROSS JOIN LATERAL get_hotel_rating(p_user_id, h.id, p_max_depth, p_base_weight) gr
    LEFT JOIN ratings u_rating ON u_rating.user_id = p_user_id AND u_rating.hotel_id = h.id
    WHERE gr.friend_count > 0
    ORDER BY gr.weighted_rating DESC, gr.friend_count DESC
    LIMIT p_limit;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

-- Упрощенная статистика друзей
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION get_friend_stats(p_user_id INTEGER)
RETURNS TABLE(
    total_friends INTEGER,
    friends_with_ratings INTEGER,
    avg_rating DECIMAL
) AS $$
BEGIN
    RETURN QUERY
    SELECT
        COUNT(DISTINCT fw.friend_id)::INTEGER,
        COUNT(DISTINCT r.user_id)::INTEGER,
        AVG(r.rating)
    FROM get_friends_with_weights(p_user_id, 3, 0.7) fw
    LEFT JOIN ratings r ON r.user_id = fw.friend_id;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

-- +goose Down
DROP FUNCTION IF EXISTS get_friend_stats(INTEGER);
DROP FUNCTION IF EXISTS get_recommendations(INTEGER, INTEGER, DECIMAL, INTEGER);
DROP FUNCTION IF EXISTS get_hotel_rating(INTEGER, INTEGER, INTEGER, DECIMAL);
DROP FUNCTION IF EXISTS get_friends_with_weights(INTEGER, INTEGER, DECIMAL);
