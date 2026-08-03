-- +goose Up
ALTER TABLE users ADD auth_token VARCHAR(255) UNIQUE;

-- +goose Down
ALTER TABLE users DROP COLUMN auth_token;
