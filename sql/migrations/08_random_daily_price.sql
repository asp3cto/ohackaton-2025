-- +goose Up
-- Случайные цены за сутки
UPDATE hotels
SET daily_price = ROUND((2000 + RANDOM() * 2000 + RANDOM() * 3)::numeric, 2)
WHERE daily_price = 0;