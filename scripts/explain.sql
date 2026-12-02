\set ON_ERROR_STOP on
\pset pager off

-- 00. Lingkungan dan distribusi data ----------------------------------------
\o docs/query-plans/00-environment-and-data.txt
\qecho == versi dan setting
SELECT version();
SHOW shared_buffers;
SHOW work_mem;
SHOW effective_cache_size;
SHOW random_page_cost;
SHOW max_parallel_workers_per_gather;

\qecho == jumlah row
SELECT (SELECT count(*) FROM authors)  AS authors,
       (SELECT count(*) FROM articles) AS articles;

\qecho == 3 author teratas
SELECT author_id, count(*) AS n,
       round(100.0 * count(*) / (SELECT count(*) FROM articles), 1) AS pct
FROM articles GROUP BY author_id ORDER BY n DESC LIMIT 3;

\qecho == long tail (tanpa syndication)
SELECT count(*) AS tail_authors, round(avg(n), 1) AS avg_articles,
       max(n) AS max_articles, count(*) FILTER (WHERE n < 100) AS authors_under_100
FROM (SELECT author_id, count(*) AS n FROM articles
      WHERE author_id <> 'author-syndication' GROUP BY author_id) t;

\qecho == nama yang dipakai lebih dari satu author id
SELECT name, count(*) AS author_ids FROM authors GROUP BY name HAVING count(*) > 1 ORDER BY name;

\qecho == sampel judul (campuran Indonesia/Inggris)
SELECT title FROM articles ORDER BY random() LIMIT 6;

\qecho == jumlah baris yang cocok per keyword
SELECT count(*) FILTER (WHERE search_tsv @@ plainto_tsquery('simple', 'kuantum'))   AS kuantum_rows,
       count(*) FILTER (WHERE search_tsv @@ plainto_tsquery('simple', 'indonesia')) AS indonesia_rows
FROM articles;

\qecho == ukuran tabel dan index
SELECT pg_size_pretty(pg_relation_size('articles'))       AS heap,
       pg_size_pretty(pg_total_relation_size('articles')) AS total_with_indexes;
SELECT indexrelid::regclass AS index, pg_size_pretty(pg_relation_size(indexrelid)) AS size
FROM pg_index WHERE indrelid IN ('articles'::regclass, 'authors'::regclass);

-- 01. List tanpa filter -------------------------------------------------------
\o docs/query-plans/01-unfiltered.txt
EXPLAIN (ANALYZE, BUFFERS)
SELECT a.id, a.author_id, a.title, a.body, a.created_at, a.updated_at
FROM articles a
ORDER BY a.created_at DESC, a.id DESC
LIMIT 20 OFFSET 0;

-- 02. Filter author besar (Syndication Wire, 30%) ----------------------------
\o docs/query-plans/02-author-large.txt
EXPLAIN (ANALYZE, BUFFERS)
SELECT t.id, t.author_id, t.title, t.body, t.created_at, t.updated_at
FROM (SELECT id FROM authors WHERE name_norm = lower('Syndication Wire')) au
CROSS JOIN LATERAL (
    SELECT a.id, a.author_id, a.title, a.body, a.created_at, a.updated_at
    FROM articles a
    WHERE a.author_id = au.id
    ORDER BY a.created_at DESC, a.id DESC
    LIMIT 20 + 0
) t
ORDER BY t.created_at DESC, t.id DESC
LIMIT 20 OFFSET 0;


-- 03. Filter author long-tail (nama unik) ------------------------------------
\o docs/query-plans/03-author-long-tail.txt
EXPLAIN (ANALYZE, BUFFERS)
SELECT a.id, a.author_id, a.title, a.body, a.created_at, a.updated_at
FROM articles a
WHERE a.author_id IN (SELECT id FROM authors WHERE name_norm = lower('Penulis 00100'))
ORDER BY a.created_at DESC, a.id DESC
LIMIT 20 OFFSET 0;

-- 03b. (Tambahan) Filter author dengan nama kembar: 5 author id --------------
\o docs/query-plans/03b-author-duplicate-name.txt
EXPLAIN (ANALYZE, BUFFERS)
SELECT a.id, a.author_id, a.title, a.body, a.created_at, a.updated_at
FROM articles a
WHERE a.author_id IN (SELECT id FROM authors WHERE name_norm = lower('Budi Santoso'))
ORDER BY a.created_at DESC, a.id DESC
LIMIT 20 OFFSET 0;

-- 04a. Keyword langka (200 baris cocok) ---------------------------------------
\o docs/query-plans/04a-keyword-rare.txt
EXPLAIN (ANALYZE, BUFFERS)
SELECT a.id, a.author_id, a.title, a.body, a.created_at, a.updated_at
FROM articles a
WHERE a.search_tsv @@ plainto_tsquery('simple', immutable_unaccent('kuantum'))
ORDER BY a.created_at DESC, a.id DESC
LIMIT 20 OFFSET 0;

-- 04b. Keyword umum (kasus terberat) ------------------------------------------
\o docs/query-plans/04b-keyword-common.txt
EXPLAIN (ANALYZE, BUFFERS)
SELECT a.id, a.author_id, a.title, a.body, a.created_at, a.updated_at
FROM articles a
WHERE a.search_tsv @@ plainto_tsquery('simple', immutable_unaccent('indonesia'))
ORDER BY a.created_at DESC, a.id DESC
LIMIT 20 OFFSET 0;

-- 05. (Tambahan) Keyword umum + author besar: kombinasi paling berisiko -------
\o docs/query-plans/05-keyword-plus-large-author.txt
EXPLAIN (ANALYZE, BUFFERS)
SELECT a.id, a.author_id, a.title, a.body, a.created_at, a.updated_at
FROM articles a
WHERE a.author_id IN (SELECT id FROM authors WHERE name_norm = lower('Syndication Wire'))
  AND a.search_tsv @@ plainto_tsquery('simple', immutable_unaccent('indonesia'))
ORDER BY a.created_at DESC, a.id DESC
LIMIT 20 OFFSET 0;

-- 06. (Tambahan) OFFSET dalam: bukti trade-off pagination OFFSET --------------
\o docs/query-plans/06-offset-deep.txt
EXPLAIN (ANALYZE, BUFFERS)
SELECT a.id, a.author_id, a.title, a.body, a.created_at, a.updated_at
FROM articles a
ORDER BY a.created_at DESC, a.id DESC
LIMIT 20 OFFSET 500000;

-- 07. Query COUNT untuk total_items pagination --------------------------------
-- Sama persis dengan ArticleRepository.CountArticles: WHERE-nya identik dengan
-- query list di atas, tapi tanpa ORDER BY / LIMIT / OFFSET. COUNT harus
-- menghitung SEMUA baris yang cocok, jadi tidak bisa berhenti lebih awal seperti
-- LIMIT 20. Perhatikan terutama 07a (full table), 07e (keyword umum), dan 07f.
\o docs/query-plans/07-count.txt

\qecho == 07a. count tanpa filter
EXPLAIN (ANALYZE, BUFFERS)
SELECT COUNT(*) FROM articles a;

\qecho == 07b. count author besar (Syndication Wire, 30%)
EXPLAIN (ANALYZE, BUFFERS)
SELECT COUNT(*) FROM articles a
WHERE a.author_id IN (SELECT id FROM authors WHERE name_norm = lower('Syndication Wire'));

\qecho == 07c. count author long-tail (nama unik)
EXPLAIN (ANALYZE, BUFFERS)
SELECT COUNT(*) FROM articles a
WHERE a.author_id IN (SELECT id FROM authors WHERE name_norm = lower('Penulis 00100'));

\qecho == 07d. count author nama kembar (5 author id)
EXPLAIN (ANALYZE, BUFFERS)
SELECT COUNT(*) FROM articles a
WHERE a.author_id IN (SELECT id FROM authors WHERE name_norm = lower('Budi Santoso'));

\qecho == 07e. count keyword langka (kuantum)
EXPLAIN (ANALYZE, BUFFERS)
SELECT COUNT(*) FROM articles a
WHERE a.search_tsv @@ plainto_tsquery('simple', immutable_unaccent('kuantum'));

\qecho == 07f. count keyword umum (indonesia), kasus terberat
EXPLAIN (ANALYZE, BUFFERS)
SELECT COUNT(*) FROM articles a
WHERE a.search_tsv @@ plainto_tsquery('simple', immutable_unaccent('indonesia'));

\qecho == 07g. count keyword umum + author besar
EXPLAIN (ANALYZE, BUFFERS)
SELECT COUNT(*) FROM articles a
WHERE a.author_id IN (SELECT id FROM authors WHERE name_norm = lower('Syndication Wire'))
  AND a.search_tsv @@ plainto_tsquery('simple', immutable_unaccent('indonesia'));

\o