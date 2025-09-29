-- +goose Up
ALTER TABLE ratings
ALTER COLUMN review_text SET NOT NULL;

-- +goose Down
ALTER TABLE ratings
ALTER COLUMN review_text DROP NOT NULL;