-- +goose Up
ALTER TABLE hotels
ADD COLUMN daily_price NUMERIC(10, 2) NOT NULL DEFAULT 0.00;

UPDATE hotels
SET daily_price = ROUND((RANDOM() * 300 + 50)::NUMERIC, 2)
WHERE daily_price = 0.00;


-- +goose Down
ALTER TABLE hotels
DROP COLUMN IF EXISTS daily_price;