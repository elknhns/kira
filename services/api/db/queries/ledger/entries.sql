-- name: InsertJournalEntry :one
INSERT INTO ledger.journal_entries (user_id, entry_date, description, kind, idempotency_key)
VALUES ($1, $2, $3, $4, $5)
RETURNING id;

-- name: JournalEntryByKey :one
SELECT id FROM ledger.journal_entries WHERE user_id = $1 AND idempotency_key = $2;

-- name: InsertPosting :exec
INSERT INTO ledger.postings (entry_id, account_id, currency, amount) VALUES ($1, $2, $3, $4);

-- name: EntriesPage :many
-- Riwayat jurnal terbaru dulu, keyset pagination pada (entry_date, id).
SELECT j.id, j.entry_date, j.description, j.kind, j.reverses_id, r.id AS reversed_by
  FROM ledger.journal_entries j
  LEFT JOIN ledger.journal_entries r ON r.reverses_id = j.id
 WHERE j.user_id = sqlc.arg(user_id)
   AND (sqlc.narg(account_id)::uuid IS NULL
        OR EXISTS (SELECT 1 FROM ledger.postings p WHERE p.entry_id = j.id AND p.account_id = sqlc.narg(account_id)::uuid))
   AND (sqlc.narg(before_date)::date IS NULL
        OR (j.entry_date, j.id) < (sqlc.narg(before_date)::date, sqlc.narg(before_id)::uuid))
 ORDER BY j.entry_date DESC, j.id DESC
 LIMIT sqlc.arg(lim);

-- name: PostingsForEntries :many
SELECT p.entry_id, p.account_id, a.name AS account_name, a.type AS account_type, a.subtype, p.currency, p.amount
  FROM ledger.postings p JOIN ledger.accounts a ON a.id = p.account_id
 WHERE p.entry_id = ANY(sqlc.arg(entry_ids)::uuid[])
 ORDER BY p.id;

-- name: EntryHeader :one
SELECT id, user_id, entry_date, description, kind FROM ledger.journal_entries WHERE id = $1;

-- name: InsertReversalEntry :one
INSERT INTO ledger.journal_entries (user_id, entry_date, description, kind, reverses_id, idempotency_key)
VALUES ($1, $2, $3, 'reversal', $4, $5)
RETURNING id;

-- name: MirrorEnvelope :one
-- Amplop (selain pool) yang dipakai cermin sebuah jurnal.
SELECT ap.envelope_id
  FROM ledger.allocation_entries ae
  JOIN ledger.allocation_postings ap ON ap.entry_id = ae.id
  JOIN ledger.envelopes e ON e.id = ap.envelope_id
 WHERE ae.journal_entry_id = $1 AND e.kind <> 'pool'
 LIMIT 1;

-- name: BalancesAt :many
-- Saldo mentah (debit +) tiap akun aset & utang pada beberapa tanggal sekaligus.
SELECT d.as_of::date AS as_of, a.id AS account_id, a.type, a.subtype, a.currency,
       coalesce(sum(p.amount), 0)::numeric(19,4) AS balance
  FROM unnest(sqlc.arg(dates)::date[]) AS d(as_of)
  CROSS JOIN ledger.accounts a
  LEFT JOIN (ledger.postings p JOIN ledger.journal_entries j ON j.id = p.entry_id)
         ON p.account_id = a.id AND j.entry_date <= d.as_of
 WHERE a.user_id = sqlc.arg(user_id) AND a.type IN ('asset', 'liability')
 GROUP BY d.as_of, a.id
 ORDER BY d.as_of, a.id;

-- name: Flows :many
-- Arus pendapatan & beban dalam rentang tanggal. Revaluasi dan saldo awal bukan arus kas.
SELECT a.id, a.name, a.type, a.subtype, a.currency, sum(p.amount)::numeric(19,4) AS amount
  FROM ledger.postings p
  JOIN ledger.journal_entries j ON j.id = p.entry_id
  JOIN ledger.accounts a ON a.id = p.account_id
 WHERE a.user_id = sqlc.arg(user_id) AND a.type IN ('income', 'expense')
   AND j.kind IN ('normal', 'reversal')
   AND j.entry_date BETWEEN sqlc.arg(from_date) AND sqlc.arg(to_date)
 GROUP BY a.id
 ORDER BY a.type, a.created_at;
