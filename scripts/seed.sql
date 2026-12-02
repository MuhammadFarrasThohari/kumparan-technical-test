\set ON_ERROR_STOP on
\timing on

-- ============================================================
-- SAFETY: script ini TRUNCATE tabel, jadi cuma boleh jalan di DB bench
-- (ganti nama di bawah kalau database bench lu namanya lain)
-- ============================================================
SELECT current_database() = 'article_bench' AS is_bench \gset
\if :is_bench
\else
    \echo 'Seed hanya boleh dijalankan di database article_bench. Dibatalkan.'
    \quit
\endif


-- ============================================================
-- 0. PREPARATION
-- ============================================================

-- Drop secondary indexes sementara (insert massal jauh lebih cepat tanpa index).
-- Primary key dan index di tabel authors tetap.
DROP INDEX IF EXISTS idx_articles_created;
DROP INDEX IF EXISTS idx_articles_author_created;
DROP INDEX IF EXISTS idx_articles_search;

TRUNCATE TABLE articles, authors;

-- Nilai acak yang bisa diulang (best effort).
SELECT setseed(0.42);


-- ============================================================
-- 1. AUTHORS
-- ============================================================

INSERT INTO authors (id, name)
VALUES ('author-syndication', 'Syndication Wire');

INSERT INTO authors (id, name)
SELECT
    'author-' || lpad(n::text, 5, '0'),
    CASE
        WHEN n BETWEEN 1 AND 5  THEN 'Budi Santoso'   -- 5 id berbeda, nama sama
        WHEN n BETWEEN 6 AND 8  THEN 'Sari Dewi'      -- 3 id
        WHEN n BETWEEN 9 AND 10 THEN 'John Smith'     -- 2 id
        ELSE 'Penulis ' || lpad(n::text, 5, '0')
    END
FROM generate_series(1, 20000) AS n;


-- ============================================================
-- 2. RANDOM TEXT GENERATOR
-- ============================================================

CREATE OR REPLACE FUNCTION pg_temp.rand_words(
    vocab       text[],
    word_count  int,
    extra_count int
)
RETURNS text
LANGUAGE plpgsql
VOLATILE
AS $$
DECLARE
    result text := '';
    i int;
BEGIN
    FOR i IN 1..word_count LOOP
        result := result ||
            vocab[1 + floor(random() * array_length(vocab, 1))::int] || ' ';
    END LOOP;

    -- token sintetis supaya kosakata punya "ekor panjang" seperti bahasa asli
    FOR i IN 1..extra_count LOOP
        result := result || 'kt' || floor(random() * 50000)::int || ' ';
    END LOOP;

    RETURN trim(result);
END;
$$;


-- ============================================================
-- 3. TEXT POOL
-- ============================================================

CREATE TEMP TABLE text_pool (
    lang  text NOT NULL,
    n     int  NOT NULL,
    title text NOT NULL,
    para  text NOT NULL,
    PRIMARY KEY (lang, n)
) ON COMMIT PRESERVE ROWS;

WITH vocabulary AS (
    SELECT
        ARRAY[
            'pemerintah', 'ekonomi', 'harga', 'pasar',
            'teknologi', 'pendidikan', 'kesehatan', 'jakarta',
            'indonesia', 'investasi', 'perusahaan', 'masyarakat',
            'program', 'kebijakan', 'laporan', 'minggu',
            'tahun', 'baru', 'besar', 'naik', 'turun',
            'menteri', 'data', 'pengguna', 'aplikasi',
            'layanan', 'kota', 'transportasi', 'energi',
            'lingkungan'
        ] AS id_words,

        ARRAY[
            'government', 'economy', 'price', 'market',
            'technology', 'education', 'health', 'city',
            'investment', 'company', 'community', 'program',
            'policy', 'report', 'week', 'year', 'new',
            'growth', 'rise', 'fall', 'minister', 'data',
            'users', 'application', 'service', 'transport',
            'energy', 'environment', 'startup', 'digital'
        ] AS en_words
)
INSERT INTO text_pool (lang, n, title, para)
SELECT
    languages.lang,
    numbers.n,
    pg_temp.rand_words(vocab.words, 5, 0),
    pg_temp.rand_words(vocab.words, 12, 3)
FROM vocabulary v
CROSS JOIN (VALUES ('id'), ('en'), ('mix')) AS languages(lang)
CROSS JOIN generate_series(0, 1999) AS numbers(n)
CROSS JOIN LATERAL (
    SELECT CASE languages.lang
        WHEN 'id' THEN v.id_words
        WHEN 'en' THEN v.en_words
        ELSE v.id_words || v.en_words
    END AS words
) AS vocab;


-- ============================================================
-- 4. ARTICLES: 1,000,000 ROWS
-- ============================================================

INSERT INTO articles (
    id,
    author_id,
    title,
    body,
    created_at,
    updated_at
)
SELECT
    'art-' || lpad(s.i::text, 8, '0'),

    -- Tepat 30% milik syndication.
    CASE
        WHEN s.i % 10 < 3 THEN 'author-syndication'
        ELSE 'author-' || lpad(s.author_number::text, 5, '0')
    END,

    -- 200 baris dengan kata langka.
    t.title ||
        CASE
            WHEN s.i % 5000 = 0 THEN ' kuantum'
            ELSE ''
        END,

    p1.para || ' ' || p2.para || ' ' || p3.para,

    s.created_at,
    s.created_at   -- belum pernah diedit, jadi updated_at = created_at

FROM (
    SELECT
        i,

        (ARRAY['id', 'en', 'mix'])[1 + i % 3] AS lang,

        ((hashtext(i::text || 't')  & 2147483647) % 2000) AS title_number,
        ((hashtext(i::text || 'p1') & 2147483647) % 2000) AS para1_number,
        ((hashtext(i::text || 'p2') & 2147483647) % 2000) AS para2_number,
        ((hashtext(i::text || 'p3') & 2147483647) % 2000) AS para3_number,

        ((hashtext(i::text || 'a')  & 2147483647) % 20000 + 1) AS author_number,

        timestamptz '2025-01-01'
            + random() * interval '700 days' AS created_at

    FROM generate_series(1, 1000000) AS i
) AS s

JOIN text_pool t
    ON t.lang = s.lang AND t.n = s.title_number

JOIN text_pool p1
    ON p1.lang = s.lang AND p1.n = s.para1_number

JOIN text_pool p2
    ON p2.lang = s.lang AND p2.n = s.para2_number

JOIN text_pool p3
    ON p3.lang = s.lang AND p3.n = s.para3_number;


-- ============================================================
-- 5. RECREATE INDEXES
-- ============================================================

CREATE INDEX idx_articles_created
    ON articles (created_at DESC, id DESC);

CREATE INDEX idx_articles_author_created
    ON articles (author_id, created_at DESC, id DESC);

CREATE INDEX idx_articles_search
    ON articles USING GIN (search_tsv);


-- ============================================================
-- 6. UPDATE STATISTICS
-- ============================================================

VACUUM (ANALYZE) authors;
VACUUM (ANALYZE) articles;


-- ============================================================
-- 7. VALIDATION
-- ============================================================

SELECT
    COUNT(*) AS total_articles,
    COUNT(*) FILTER (WHERE author_id = 'author-syndication') AS syndicated_articles,
    COUNT(*) FILTER (WHERE title LIKE '%kuantum')            AS rare_keyword_articles,
    COUNT(*) FILTER (WHERE updated_at <> created_at)         AS edited_articles
FROM articles;

SELECT
    COUNT(*)              AS total_authors,
    COUNT(DISTINCT name)  AS unique_author_names
FROM authors;

-- Marker for Docker Compose: the API waits for the full seed, including indexes and ANALYZE.
CREATE TABLE seed_status (
    seeded_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
INSERT INTO seed_status DEFAULT VALUES;
