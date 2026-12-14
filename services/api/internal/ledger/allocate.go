package ledger

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/shopspring/decimal"

	"kira/services/api/internal/ledger/store"
	"kira/services/api/internal/platform"
)

// Allocation adalah satu baris pembagian: nominal yang masuk ke amplop tujuan.
type Allocation struct {
	Envelope uuid.UUID
	Amount   decimal.Decimal
}

// AllocateFromUnassigned membagi dana dari Belum dialokasikan ke beberapa amplop dalam
// satu entri alokasi (source "rule"). Idempoten per idempotencyKey: pemanggilan ulang
// mengembalikan entri yang sudah ada tanpa menulis apa pun.
func (l *Ledger) AllocateFromUnassigned(ctx context.Context, user uuid.UUID, date time.Time, idempotencyKey string, allocs []Allocation) (uuid.UUID, error) {
	if idempotencyKey == "" || len(allocs) == 0 {
		return uuid.Nil, fmt.Errorf("%w: butuh idempotency key dan minimal satu alokasi", ErrInvalidEntry)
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
		sys, err := systemEnvelopes(ctx, q, user)
		if err != nil {
			return err
		}
		total := decimal.Zero
		for _, a := range allocs {
			if !a.Amount.IsPositive() || a.Envelope == sys.unassigned {
				return fmt.Errorf("%w: nominal alokasi harus > 0 dan ke amplop selain Belum dialokasikan", ErrInvalidEntry)
			}
			if err := checkEnvelope(ctx, q, user, a.Envelope); err != nil {
				return err
			}
			total = total.Add(a.Amount)
		}
		id, err = q.InsertAllocationEntry(ctx, store.InsertAllocationEntryParams{UserID: user, EntryDate: date, Source: "rule", IdempotencyKey: key})
		if err != nil {
			return err
		}
		for _, a := range allocs {
			if err := q.InsertAllocationPosting(ctx, store.InsertAllocationPostingParams{EntryID: id, EnvelopeID: a.Envelope, Amount: a.Amount}); err != nil {
				return err
			}
		}
		return q.InsertAllocationPosting(ctx, store.InsertAllocationPostingParams{EntryID: id, EnvelopeID: sys.unassigned, Amount: total.Neg()})
	})
	return id, mapErr(err)
}

// EnvelopeActivity mengembalikan arus uang riil per amplop dalam [from, to): negatif = uang
// keluar (belanja dari amplop), positif = uang masuk (pendapatan ke Belum dialokasikan).
// Pindah dana antar amplop tidak dihitung.
func (l *Ledger) EnvelopeActivity(ctx context.Context, user uuid.UUID, from, to time.Time) (map[uuid.UUID]decimal.Decimal, error) {
	rows, err := store.New(l.db).EnvelopeActivity(ctx, store.EnvelopeActivityParams{UserID: user, FromDate: from, ToDate: to})
	if err != nil {
		return nil, mapErr(err)
	}
	out := make(map[uuid.UUID]decimal.Decimal, len(rows))
	for _, r := range rows {
		out[r.EnvelopeID] = r.Amount
	}
	return out, nil
}
