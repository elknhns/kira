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

-- name: InsertRuleRun :one
-- Exactly-once: UNIQUE (rule_id, trigger_ref). Konflik → tidak ada baris (pakai RuleRunByRef).
INSERT INTO budget.rule_runs (rule_id, trigger_ref, allocation_entry_id, status, result)
VALUES (@rule_id, @trigger_ref, @allocation_entry_id, @status, @result)
ON CONFLICT (rule_id, trigger_ref) DO NOTHING
RETURNING id, rule_id, trigger_ref, status, result, created_at;

-- name: RuleRunByRef :one
SELECT id, rule_id, trigger_ref, status, result, created_at
  FROM budget.rule_runs
 WHERE rule_id = @rule_id AND trigger_ref = @trigger_ref;

-- name: RecentRuleRuns :many
SELECT id, rule_id, trigger_ref, status, result, created_at
  FROM budget.rule_runs
 WHERE rule_id = @rule_id
 ORDER BY created_at DESC, id
 LIMIT @row_limit;
