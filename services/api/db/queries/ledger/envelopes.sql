-- name: CreateEnvelope :one
INSERT INTO ledger.envelopes (user_id, name, kind, sort_order)
VALUES ($1, $2, $3, $4)
RETURNING id;

-- name: SystemEnvelope :one
SELECT id FROM ledger.envelopes WHERE user_id = $1 AND kind = $2 AND archived_at IS NULL;

-- name: EnvelopeOwner :one
SELECT user_id, kind FROM ledger.envelopes WHERE id = $1 AND archived_at IS NULL;

-- name: EnvelopesWithBalance :many
SELECT e.id, e.name, e.kind, e.sort_order,
       coalesce(sum(ap.amount), 0)::numeric(19,4) AS balance
  FROM ledger.envelopes e
  LEFT JOIN ledger.allocation_postings ap ON ap.envelope_id = e.id
 WHERE e.user_id = $1 AND e.archived_at IS NULL
 GROUP BY e.id
 ORDER BY e.sort_order, e.name;

-- name: InsertAllocationEntry :one
INSERT INTO ledger.allocation_entries (user_id, entry_date, source, journal_entry_id, idempotency_key)
VALUES ($1, $2, $3, $4, $5)
RETURNING id;

-- name: AllocationEntryByKey :one
SELECT id FROM ledger.allocation_entries WHERE user_id = $1 AND idempotency_key = $2;

-- name: InsertAllocationPosting :exec
INSERT INTO ledger.allocation_postings (entry_id, envelope_id, amount) VALUES ($1, $2, $3);

-- name: EnvelopeActivity :many
-- Arus uang riil per amplop dalam rentang tanggal: hanya cermin jurnal (bukan pindah antar amplop).
SELECT ap.envelope_id, sum(ap.amount)::numeric(19,4) AS amount
  FROM ledger.allocation_postings ap
  JOIN ledger.allocation_entries ae ON ae.id = ap.entry_id
 WHERE ae.user_id = @user_id AND ae.source = 'mirror'
   AND ae.entry_date >= @from_date AND ae.entry_date < @to_date
 GROUP BY ap.envelope_id;
