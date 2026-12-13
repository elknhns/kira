-- name: CreateAccount :one
INSERT INTO ledger.accounts (user_id, name, type, subtype, currency, on_budget)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING id, created_at;

-- name: AccountForPosting :one
SELECT id, user_id, currency, on_budget, archived_at FROM ledger.accounts WHERE id = $1;

-- name: AccountsWithBalance :many
SELECT a.id, a.name, a.type, a.subtype, a.currency, a.on_budget, a.created_at,
       coalesce(sum(p.amount), 0)::numeric(19,4) AS balance
  FROM ledger.accounts a
  LEFT JOIN ledger.postings p ON p.account_id = a.id
 WHERE a.user_id = $1 AND a.archived_at IS NULL
 GROUP BY a.id
 ORDER BY a.type, a.created_at;
