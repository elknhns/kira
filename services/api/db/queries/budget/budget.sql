-- Kepemilikan amplop dibaca lewat view ledger (modul lain tidak membaca tabel ledger langsung).

-- name: UpsertBudget :exec
INSERT INTO budget.envelope_budgets (envelope_id, month, budgeted)
VALUES (@envelope_id, @month, @budgeted)
ON CONFLICT (envelope_id, month) DO UPDATE SET budgeted = EXCLUDED.budgeted;

-- name: BudgetsForMonth :many
SELECT b.envelope_id, b.budgeted
  FROM budget.envelope_budgets b
  JOIN ledger.v_envelope_balances v ON v.envelope_id = b.envelope_id
 WHERE v.user_id = @user_id AND b.month = @month;

-- name: InsertRule :one
INSERT INTO budget.rules (user_id, name, trigger_type, trigger_cfg, actions)
VALUES (@user_id, @name, @trigger_type, @trigger_cfg, @actions)
RETURNING id;

-- name: RulesForUser :many
SELECT id, name, trigger_type, trigger_cfg, actions, enabled
  FROM budget.rules
 WHERE user_id = @user_id
 ORDER BY name, id;

-- name: RuleByID :one
SELECT id, name, trigger_type, trigger_cfg, actions, enabled
  FROM budget.rules
 WHERE id = @id AND user_id = @user_id;

-- name: UpdateRule :execrows
UPDATE budget.rules
   SET name = @name, trigger_cfg = @trigger_cfg, actions = @actions, enabled = @enabled
 WHERE id = @id AND user_id = @user_id;

-- name: InsertRuleRun :one
-- Satu run aktif per gaji: indeks unik parsial rule_runs_one_active. Konflik → tidak ada baris
-- (pakai ActiveRuleRun). Run yang dibatalkan tidak menghalangi attempt berikutnya.
INSERT INTO budget.rule_runs (rule_id, trigger_ref, attempt, allocation_entry_id, status, result)
VALUES (@rule_id, @trigger_ref, @attempt, @allocation_entry_id, @status, @result)
ON CONFLICT (rule_id, trigger_ref) WHERE reverted_at IS NULL DO NOTHING
RETURNING id, rule_id, trigger_ref, attempt, allocation_entry_id, status, result, created_at, reverted_at;

-- name: ActiveRuleRun :one
SELECT id, rule_id, trigger_ref, attempt, allocation_entry_id, status, result, created_at, reverted_at
  FROM budget.rule_runs
 WHERE rule_id = @rule_id AND trigger_ref = @trigger_ref AND reverted_at IS NULL;

-- name: LastAttempt :one
SELECT coalesce(max(attempt), 0)::smallint AS attempt
  FROM budget.rule_runs
 WHERE rule_id = @rule_id AND trigger_ref = @trigger_ref;

-- name: RuleRunByID :one
SELECT id, rule_id, trigger_ref, attempt, allocation_entry_id, status, result, created_at, reverted_at
  FROM budget.rule_runs
 WHERE id = @id AND rule_id = @rule_id;

-- name: MarkRuleRunReverted :one
UPDATE budget.rule_runs
   SET reverted_at = now(), reversal_entry_id = @reversal_entry_id
 WHERE id = @id AND reverted_at IS NULL
RETURNING id, rule_id, trigger_ref, attempt, allocation_entry_id, status, result, created_at, reverted_at;

-- name: ActiveRunRefs :many
-- trigger_ref gaji yang sudah punya run aktif, untuk menghitung gaji yang menunggu.
SELECT trigger_ref FROM budget.rule_runs WHERE rule_id = @rule_id AND reverted_at IS NULL;

-- name: RecentRuleRuns :many
SELECT id, rule_id, trigger_ref, attempt, allocation_entry_id, status, result, created_at, reverted_at
  FROM budget.rule_runs
 WHERE rule_id = @rule_id
 ORDER BY created_at DESC, id
 LIMIT @row_limit;
