-- +goose Up
CREATE TABLE authors (
    id   UUID PRIMARY KEY,
    name TEXT NOT NULL
);

CREATE INDEX idx_authors_name ON authors (name);

-- +goose Down
DROP TABLE authors;
DROP INDEX idx_authors_name;
