-- +goose Up
ALTER TABLE investment ADD COLUMN custom_id VARCHAR(50);
-- +goose Down
ALTER TABLE investment DROP COLUMN IF EXISTS custom_id;
