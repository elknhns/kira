package ledger

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"kira/services/api/internal/ledger/store"
	"kira/services/api/internal/platform"
)

// ErrEnvelopeNotEmpty: amplop hanya bisa diarsipkan bila saldonya nol.
var ErrEnvelopeNotEmpty = errors.New("ledger: saldo amplop belum nol")

// RenameEnvelope mengganti nama amplop spending/goal milik user.
func (l *Ledger) RenameEnvelope(ctx context.Context, user, id uuid.UUID, name string) error {
	n, err := store.New(l.db).RenameEnvelope(ctx, store.RenameEnvelopeParams{ID: id, UserID: user, Name: name})
	if err != nil {
		return mapErr(err)
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

// ArchiveEnvelope menyembunyikan amplop spending/goal bersaldo nol. Riwayat alokasinya tetap
// (append-only); amplop arsip tidak bisa dipakai lagi (checkEnvelope → ErrNotFound).
func (l *Ledger) ArchiveEnvelope(ctx context.Context, user, id uuid.UUID) error {
	q := store.New(l.db)
	n, err := q.ArchiveEnvelope(ctx, store.ArchiveEnvelopeParams{ID: id, UserID: user})
	if err != nil || n == 1 {
		return mapErr(err)
	}
	o, err := q.EnvelopeOwner(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && (o.UserID != user || (EnvelopeKind(o.Kind) != EnvelopeSpending && EnvelopeKind(o.Kind) != EnvelopeGoal))) {
		return ErrNotFound
	}
	if err != nil {
		return mapErr(err)
	}
	return ErrEnvelopeNotEmpty
}

// ReorderEnvelopes memberi sort_order 1..n sesuai urutan ids. Semua id harus amplop
// spending/goal aktif milik user; kalau satu saja tidak, tidak ada yang berubah.
func (l *Ledger) ReorderEnvelopes(ctx context.Context, user uuid.UUID, ids []uuid.UUID) error {
	seen := make(map[uuid.UUID]bool, len(ids))
	for _, id := range ids {
		if seen[id] {
			return fmt.Errorf("%w: id amplop dobel", ErrInvalidEntry)
		}
		seen[id] = true
	}
	return mapErr(platform.InTx(ctx, l.db, func(tx pgx.Tx) error {
		q := store.New(tx)
		for i, id := range ids {
			n, err := q.SetEnvelopeOrder(ctx, store.SetEnvelopeOrderParams{ID: id, UserID: user, SortOrder: int32(i + 1)})
			if err != nil {
				return err
			}
			if n == 0 {
				return ErrNotFound
			}
		}
		return nil
	}))
}

// ReverseAllocation membalik satu jurnal amplop (mis. hasil aturan gajian) dengan jurnal baru
// yang nominalnya berlawanan; jurnal lama tetap ada (append-only). Idempoten per key.
// Amplop yang sudah diarsipkan tidak bisa menerima balikan (ErrNotFound).
func (l *Ledger) ReverseAllocation(ctx context.Context, user, entry uuid.UUID, date time.Time, idempotencyKey string) (uuid.UUID, error) {
	if idempotencyKey == "" {
		return uuid.Nil, fmt.Errorf("%w: butuh idempotency key", ErrInvalidEntry)
	}
	var id uuid.UUID
	err := platform.InTx(ctx, l.db, func(tx pgx.Tx) error {
		q := store.New(tx)
		key := &idempotencyKey
		existing, err := q.AllocationEntryByKey(ctx, store.AllocationEntryByKeyParams{UserID: user, IdempotencyKey: key})
		if err == nil {
			id = existing
			return nil
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		postings, err := q.AllocationPostingsForEntry(ctx, store.AllocationPostingsForEntryParams{EntryID: entry, UserID: user})
		if err != nil {
			return err
		}
		if len(postings) == 0 {
			return ErrNotFound
		}
		for _, p := range postings {
			if err := checkEnvelope(ctx, q, user, p.EnvelopeID); err != nil {
				return err
			}
		}
		if id, err = q.InsertAllocationEntry(ctx, store.InsertAllocationEntryParams{UserID: user, EntryDate: date, Source: "manual", IdempotencyKey: key}); err != nil {
			return err
		}
		for _, p := range postings {
			if err := q.InsertAllocationPosting(ctx, store.InsertAllocationPostingParams{EntryID: id, EnvelopeID: p.EnvelopeID, Amount: p.Amount.Neg()}); err != nil {
				return err
			}
		}
		return nil
	})
	return id, mapErr(err)
}
