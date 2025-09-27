-- Упрощенные примеры использования

-- 1. Получение рекомендаций для пользователя
SELECT 
    hotel_name,
    ROUND(rating::numeric, 2) as rating,
    friend_count,
    ROUND(own_rating::numeric, 2) as own_rating
FROM get_recommendations(1, 3, 0.7, 5);

-- 2. Оценка конкретного отеля
SELECT 
    h.name,
    ROUND(gr.weighted_rating::numeric, 2) as rating,
    gr.friend_count
FROM hotels h
CROSS JOIN LATERAL get_hotel_rating(1, h.id, 3, 0.7) gr
WHERE h.id = 2;

-- 3. Статистика друзей
SELECT * FROM get_friend_stats(1);

-- 4. Сравнение разных весов
SELECT 
    hotel_name,
    ROUND(rating::numeric, 2) as rating_07,
    friend_count
FROM get_recommendations(1, 3, 0.7, 5)
ORDER BY rating DESC;

-- 5. Отели с наибольшим количеством оценок от друзей
SELECT 
    h.name,
    COUNT(r.id) as ratings_count,
    ROUND(AVG(r.rating)::numeric, 2) as avg_rating
FROM hotels h
JOIN ratings r ON r.hotel_id = h.id
WHERE r.user_id IN (SELECT friend_id FROM get_friends_with_weights(1, 3, 0.7))
GROUP BY h.id, h.name
ORDER BY ratings_count DESC;
