-- +goose Up
Create TABLE articles (
    id        UUID PRIMARY KEY,
    author_id UUID REFERENCES authors(id),
    title     TEXT NOT NULL,
    body      TEXT NOT NULL,
    created_at TIMESTAMP DEFAULT NOW(),
    search_vector tsvector GENERATED ALWAYS AS (
        setweight(to_tsvector('simple', coalesce(title, '')), 'A') ||
        setweight(to_tsvector('simple', coalesce(body,  '')), 'B')
    ) STORED

);

Create INDEX idx_articles_created ON articles (created_at DESC, id DESC);
Create INDEX idx_articles_author_created ON articles (author_id, created_at DESC, id DESC);
Create INDEX idx_articles_search ON articles USING GIN (search_vector);

-- +goose Down
DROP TABLE articles;
DROP INDEX idx_articles_created;
DROP INDEX idx_articles_author_created;
DROP INDEX idx_articles_search;
