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

-- name: RenameAccount :execrows
UPDATE ledger.accounts SET name = @name
 WHERE id = @id AND user_id = @user_id AND archived_at IS NULL;

-- name: ArchiveAccount :execrows
-- Hanya akun bersaldo nol: saldo yang "hilang" dari daftar akan merusak Σ amplop = Σ on-budget.
UPDATE ledger.accounts a SET archived_at = now()
 WHERE a.id = @id AND a.user_id = @user_id AND a.archived_at IS NULL
   AND (SELECT coalesce(sum(p.amount), 0) FROM ledger.postings p WHERE p.account_id = a.id) = 0;

-- name: AccountOwnedActive :one
SELECT EXISTS (SELECT 1 FROM ledger.accounts WHERE id = @id AND user_id = @user_id AND archived_at IS NULL);
