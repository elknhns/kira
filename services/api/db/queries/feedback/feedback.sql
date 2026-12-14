-- name: Submit :one
-- Menyimpan satu feedback hanya kalau client ini dan total hari ini masih di bawah batas.
-- Tidak ada baris yang kembali = batas tercapai (pgx.ErrNoRows).
INSERT INTO feedback.messages (day, client, page, locale, sentiment, message)
SELECT @day, @client, @page, @locale, @sentiment, @message
 WHERE (SELECT count(*) FROM feedback.messages m WHERE m.day = @day AND m.client = @client) < @max_per_client::int
   AND (SELECT count(*) FROM feedback.messages m WHERE m.day = @day) < @max_total::int
RETURNING id;

-- name: Recent :many
SELECT id, created_at, page, locale, sentiment, message
  FROM feedback.messages ORDER BY created_at DESC LIMIT @lim;
