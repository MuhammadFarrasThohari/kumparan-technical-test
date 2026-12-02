CREATE EXTENSION IF NOT EXISTS unaccent;

-- unaccent() bawaan bukan IMMUTABLE, dibungkus supaya boleh dipakai di generated column
CREATE FUNCTION immutable_unaccent(text) RETURNS text AS $$
  SELECT public.unaccent('public.unaccent', $1)
$$ LANGUAGE sql IMMUTABLE PARALLEL SAFE STRICT;

CREATE TABLE authors (
    id         TEXT PRIMARY KEY,
    name       TEXT NOT NULL,
    name_norm  TEXT GENERATED ALWAYS AS (lower(name)) STORED,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- nama TIDAK unique (beberapa author boleh namanya sama), jadi index biasa
CREATE INDEX idx_authors_name_norm ON authors (name_norm);

CREATE TABLE articles (
    id         TEXT PRIMARY KEY,
    author_id  TEXT NOT NULL REFERENCES authors(id),
    title      TEXT NOT NULL,
    body       TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    search_tsv TSVECTOR GENERATED ALWAYS AS (
        setweight(to_tsvector('simple', immutable_unaccent(title)), 'A') ||
        setweight(to_tsvector('simple', immutable_unaccent(body)),  'B')
    ) STORED
);

CREATE INDEX idx_articles_created
    ON articles (created_at DESC, id DESC);

CREATE INDEX idx_articles_author_created
    ON articles (author_id, created_at DESC, id DESC);

CREATE INDEX idx_articles_search
    ON articles USING GIN (search_tsv);

-- otomatis isi updated_at setiap kali baris articles di-UPDATE
CREATE FUNCTION set_updated_at() RETURNS trigger AS $$
BEGIN
    NEW.updated_at := now();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trg_articles_set_updated_at
    BEFORE UPDATE ON articles
    FOR EACH ROW
    EXECUTE FUNCTION set_updated_at();