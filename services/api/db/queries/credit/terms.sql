-- name: UpsertTerms :exec
INSERT INTO credit.credit_terms (account_id, credit_limit, statement_day, due_day, monthly_rate)
VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (account_id) DO UPDATE
  SET credit_limit = EXCLUDED.credit_limit, statement_day = EXCLUDED.statement_day,
      due_day = EXCLUDED.due_day, monthly_rate = EXCLUDED.monthly_rate;

-- name: TermsForUser :many
SELECT t.account_id, t.credit_limit, t.statement_day, t.due_day, t.monthly_rate
  FROM credit.credit_terms t JOIN ledger.v_account_balances a ON a.account_id = t.account_id
 WHERE a.user_id = $1;

-- name: InsertInstallment :one
INSERT INTO credit.installments (account_id, description, principal, monthly_amount, tenor_months, start_month)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING id;

-- name: InstallmentsForUser :many
SELECT i.id, i.account_id, i.description, i.principal, i.monthly_amount, i.tenor_months, i.start_month
  FROM credit.installments i JOIN ledger.v_account_balances a ON a.account_id = i.account_id
 WHERE a.user_id = $1
 ORDER BY i.start_month, i.id;
