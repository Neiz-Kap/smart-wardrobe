-- +goose Up
-- Keeps the fact that a load was cancelled after it is archived, so the
-- history does not present unwashed items as washed.
ALTER TABLE loads ADD COLUMN cancelled BOOLEAN NOT NULL DEFAULT 0;

-- +goose Down
ALTER TABLE loads DROP COLUMN cancelled;
