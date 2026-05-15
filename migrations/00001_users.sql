-- +goose Up
SELECT 'up SQL query';

CREATE TABLE IF NOT EXISTS users(
    id UUID PRIMARY KEY,
    email TEXT NOT NULL UNIQUE,
    username TEXT NOT NULL,
    status TEXT NOT NULL DEFAULT 'free',
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    deleted_at TIMESTAMPTZ
);

CREATE TABLE IF NOT EXISTS settings(
    user_id UUID PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    theme INT NOT NULL DEFAULT 0,
    timezone TEXT,
    lang VARCHAR(2) NOT NULL DEFAULT 'en'
);

-- +goose Down
SELECT 'down SQL query';

DROP TABLE IF EXISTS users CASCADE;
DROP TABLE IF EXISTS settings CASCADE;