-- name: TakeMessage :one
-- Menambah satu pesan untuk client hari ini, hanya kalau belum mencapai batas.
-- Tidak ada baris yang kembali = batas tercapai (pgx.ErrNoRows).
INSERT INTO aiquota.ai_usage_daily AS u (user_id, day, client, messages)
VALUES (@user_id, @day, @client, 1)
ON CONFLICT (user_id, day, client) DO UPDATE SET messages = u.messages + 1
 WHERE u.messages < @max_messages::int
RETURNING messages;

-- name: MessagesOnDay :one
SELECT coalesce(sum(messages), 0)::int AS messages FROM aiquota.ai_usage_daily WHERE day = @day;

-- name: CostSince :one
SELECT coalesce(sum(cost_usd), 0)::numeric AS cost_usd FROM aiquota.ai_usage_daily WHERE day >= @since;

-- name: AddUsage :exec
INSERT INTO aiquota.ai_usage_daily AS u (user_id, day, client, tokens_in, tokens_out, cost_usd)
VALUES (@user_id, @day, @client, @tokens_in, @tokens_out, @cost_usd)
ON CONFLICT (user_id, day, client) DO UPDATE
SET tokens_in = u.tokens_in + EXCLUDED.tokens_in,
    tokens_out = u.tokens_out + EXCLUDED.tokens_out,
    cost_usd = u.cost_usd + EXCLUDED.cost_usd;
