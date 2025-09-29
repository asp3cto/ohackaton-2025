-- +goose Up
-- Миграция для создания таблиц системы рекомендаций отелей
-- Основана на дружеских связях с весовыми коэффициентами по глубине

-- Создание таблицы пользователей
CREATE TABLE users (
    id SERIAL PRIMARY KEY,
    username VARCHAR(50) UNIQUE NOT NULL,
    email VARCHAR(100) UNIQUE NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Создание таблицы отелей
CREATE TABLE hotels (
    id SERIAL PRIMARY KEY,
    name VARCHAR(200) NOT NULL,
    description TEXT NOT NULL,
    location VARCHAR(200) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Создание таблицы оценок пользователей отелей
CREATE TABLE ratings (
    id SERIAL PRIMARY KEY,
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    hotel_id INTEGER NOT NULL REFERENCES hotels(id) ON DELETE CASCADE,
    rating DECIMAL(3,2) NOT NULL CHECK (rating >= 1.0 AND rating <= 5.0),
    review_text TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(user_id, hotel_id)
);

-- Создание таблицы дружеских связей
CREATE TABLE friendships (
    id SERIAL PRIMARY KEY,
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    friend_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(user_id, friend_id),
    CHECK (user_id != friend_id)
);

-- Создание индексов для оптимизации производительности
CREATE INDEX idx_ratings_user_id ON ratings(user_id);
CREATE INDEX idx_ratings_hotel_id ON ratings(hotel_id);
CREATE INDEX idx_ratings_rating ON ratings(rating);
CREATE INDEX idx_friendships_user_id ON friendships(user_id);
CREATE INDEX idx_friendships_friend_id ON friendships(friend_id);
CREATE INDEX idx_users_username ON users(username);
CREATE INDEX idx_hotels_name ON hotels(name);

-- Функция для обновления updated_at в таблице ratings
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION update_ratings_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

-- Триггер для автоматического обновления updated_at
CREATE TRIGGER trigger_update_ratings_updated_at
    BEFORE UPDATE ON ratings
    FOR EACH ROW
    EXECUTE FUNCTION update_ratings_updated_at();


-- +goose Down
DROP TRIGGER IF EXISTS trigger_update_ratings_updated_at ON ratings;
DROP FUNCTION IF EXISTS update_ratings_updated_at();
DROP INDEX IF EXISTS idx_hotels_name;
DROP INDEX IF EXISTS idx_users_username;
DROP INDEX IF EXISTS idx_friendships_friend_id;
DROP INDEX IF EXISTS idx_friendships_user_id;
DROP INDEX IF EXISTS idx_ratings_rating;
DROP INDEX IF EXISTS idx_ratings_hotel_id;
DROP INDEX IF EXISTS idx_ratings_user_id;
DROP TABLE IF EXISTS friendships;
DROP TABLE IF EXISTS ratings;
DROP TABLE IF EXISTS hotels;
DROP TABLE IF EXISTS users;
