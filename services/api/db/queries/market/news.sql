-- name: UpsertNews :exec
-- Satu URL = satu berita. Judul/cuplikan boleh diperbarui kalau media mengubahnya.
INSERT INTO market.news_items (source, url, title, snippet, published_at, tags)
VALUES (@source, @url, @title, sqlc.narg('snippet'), @published_at, @tags)
ON CONFLICT (url) DO UPDATE
SET title = EXCLUDED.title, snippet = EXCLUDED.snippet, tags = EXCLUDED.tags, fetched_at = now();

-- name: RecentNews :many
-- Berselang-seling antar sumber (terbaru tiap media dulu), supaya satu media tidak memenuhi daftar.
SELECT id, source, url, title, snippet, published_at, tags
  FROM (SELECT n.*, row_number() OVER (PARTITION BY source ORDER BY published_at DESC, id DESC) AS rank
          FROM market.news_items n
         WHERE published_at > now() - interval '14 days') ranked
 ORDER BY rank, published_at DESC, id DESC
 LIMIT @row_limit;
