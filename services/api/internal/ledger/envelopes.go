package ledger

import (
	"context"
	"errors"
	"fmt"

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
