-- name: InsertJournalEntry :one
INSERT INTO ledger.journal_entries (user_id, entry_date, description, kind, idempotency_key)
VALUES ($1, $2, $3, $4, $5)
RETURNING id;

-- name: JournalEntryByKey :one
SELECT id FROM ledger.journal_entries WHERE user_id = $1 AND idempotency_key = $2;

-- name: InsertPosting :exec
INSERT INTO ledger.postings (entry_id, account_id, currency, amount) VALUES ($1, $2, $3, $4);
