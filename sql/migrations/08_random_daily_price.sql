-- +goose Up
-- Случайные цены за сутки
UPDATE hotels
SET daily_price = ROUND((50 + RANDOM() * 200)::numeric, 2)
WHERE daily_price = 0;