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
-- Satu jawaban selesai: token, biaya, flag pemeriksa angka, dan latensi ditambahkan.
INSERT INTO aiquota.ai_usage_daily AS u (user_id, day, client, tokens_in, tokens_out, cost_usd, answers, flagged, latency_ms_sum, latency_ms_max)
VALUES (@user_id, @day, @client, @tokens_in, @tokens_out, @cost_usd, 1, @flagged::int, @latency_ms::int, @latency_ms::int)
ON CONFLICT (user_id, day, client) DO UPDATE
SET tokens_in = u.tokens_in + EXCLUDED.tokens_in,
    tokens_out = u.tokens_out + EXCLUDED.tokens_out,
    cost_usd = u.cost_usd + EXCLUDED.cost_usd,
    answers = u.answers + 1,
    flagged = u.flagged + EXCLUDED.flagged,
    latency_ms_sum = u.latency_ms_sum + EXCLUDED.latency_ms_sum,
    latency_ms_max = greatest(u.latency_ms_max, EXCLUDED.latency_ms_max);

-- name: DayStats :one
-- Ringkasan semua client satu hari (sinyal kualitas & performa).
SELECT coalesce(sum(messages), 0)::int AS messages,
       coalesce(sum(answers), 0)::int AS answers,
       coalesce(sum(flagged), 0)::int AS flagged,
       coalesce(sum(cost_usd), 0)::numeric AS cost_usd,
       coalesce(sum(latency_ms_sum), 0)::bigint AS latency_ms_sum,
       coalesce(max(latency_ms_max), 0)::int AS latency_ms_max
  FROM aiquota.ai_usage_daily WHERE day = @day;

-- name: UserCostSince :one
-- Biaya satu user sejak tanggal tertentu (batas bulanan per user beta).
SELECT coalesce(sum(cost_usd), 0)::numeric AS cost_usd FROM aiquota.ai_usage_daily WHERE user_id = @user_id AND day >= @since;
