-- +goose Up
-- Миграция для создания таблицы рекомендаций

-- Создание таблицы рекомендаций
CREATE TABLE recommendations (
    id SERIAL PRIMARY KEY,
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    hotel_id INTEGER NOT NULL REFERENCES hotels(id) ON DELETE CASCADE,
    position INTEGER NOT NULL CHECK (position >= 1 AND position <= 10),
    weighted_rating DECIMAL(5,2) NOT NULL,
    friend_count INTEGER NOT NULL DEFAULT 0,
    own_rating DECIMAL(3,2),
    calculated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(user_id, hotel_id),
    UNIQUE(user_id, position)
);

-- Создание индексов для оптимизации производительности
CREATE INDEX idx_recommendations_user_id ON recommendations(user_id);
CREATE INDEX idx_recommendations_hotel_id ON recommendations(hotel_id);
CREATE INDEX idx_recommendations_position ON recommendations(user_id, position);
CREATE INDEX idx_recommendations_calculated_at ON recommendations(calculated_at);

-- Функция для обновления рекомендаций пользователя
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION update_user_recommendations(
    p_user_id INTEGER,
    p_max_depth INTEGER DEFAULT 3,
    p_base_weight DECIMAL DEFAULT 0.7,
    p_limit INTEGER DEFAULT 10
)
RETURNS VOID AS $$
BEGIN
    -- Удаляем старые рекомендации для пользователя
    DELETE FROM recommendations WHERE user_id = p_user_id;
    
    -- Вставляем новые рекомендации
    INSERT INTO recommendations (user_id, hotel_id, position, weighted_rating, friend_count, own_rating)
    SELECT 
        p_user_id,
        rec.hotel_id,
        ROW_NUMBER() OVER (ORDER BY rec.rating DESC, rec.friend_count DESC) as position,
        rec.rating,
        rec.friend_count,
        rec.own_rating
    FROM get_recommendations(p_user_id, p_max_depth, p_base_weight, p_limit) rec;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

-- +goose Down
DROP FUNCTION IF EXISTS update_user_recommendations(INTEGER, INTEGER, DECIMAL, INTEGER);
DROP INDEX IF EXISTS idx_recommendations_calculated_at;
DROP INDEX IF EXISTS idx_recommendations_position;
DROP INDEX IF EXISTS idx_recommendations_hotel_id;
DROP INDEX IF EXISTS idx_recommendations_user_id;
DROP TABLE IF EXISTS recommendations;
