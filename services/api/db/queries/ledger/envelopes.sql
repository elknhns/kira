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

-- name: RenameEnvelope :execrows
UPDATE ledger.envelopes SET name = @name
 WHERE id = @id AND user_id = @user_id AND archived_at IS NULL AND kind IN ('spending', 'goal');

-- name: ArchiveEnvelope :execrows
-- Hanya amplop bersaldo nol: saldo yang "hilang" dari daftar akan merusak Σ amplop = Σ on-budget.
UPDATE ledger.envelopes e SET archived_at = now()
 WHERE e.id = @id AND e.user_id = @user_id AND e.archived_at IS NULL AND e.kind IN ('spending', 'goal')
   AND (SELECT coalesce(sum(ap.amount), 0) FROM ledger.allocation_postings ap WHERE ap.envelope_id = e.id) = 0;

-- name: SetEnvelopeOrder :execrows
UPDATE ledger.envelopes SET sort_order = @sort_order
 WHERE id = @id AND user_id = @user_id AND archived_at IS NULL AND kind IN ('spending', 'goal');

-- name: AllocationPostingsForEntry :many
SELECT ap.envelope_id, ap.amount
  FROM ledger.allocation_postings ap
  JOIN ledger.allocation_entries ae ON ae.id = ap.entry_id
 WHERE ae.id = @entry_id AND ae.user_id = @user_id
 ORDER BY ap.id;
