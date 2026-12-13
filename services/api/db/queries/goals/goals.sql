-- name: UpsertGoal :exec
INSERT INTO goals.goals (envelope_id, target_amount, target_date, priority)
VALUES (@envelope_id, @target_amount, sqlc.narg('target_date'), @priority)
ON CONFLICT (envelope_id) DO UPDATE
SET target_amount = EXCLUDED.target_amount, target_date = EXCLUDED.target_date, priority = EXCLUDED.priority;

-- name: GoalsForUser :many
-- Saldo & kepemilikan dibaca lewat view ledger (aturan: modul lain tidak membaca tabel ledger langsung).
SELECT g.envelope_id, g.target_amount, g.target_date, g.priority, v.balance
  FROM goals.goals g
  JOIN ledger.v_envelope_balances v ON v.envelope_id = g.envelope_id
 WHERE v.user_id = @user_id
 ORDER BY g.priority, g.envelope_id;
