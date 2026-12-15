package ledger

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"kira/services/api/internal/ledger/store"
)

// Movement: perubahan saldo satu akun dalam satu jurnal (+ debit, − kredit).
type Movement struct {
	Date   time.Time
	Amount decimal.Decimal
}

// CategoryHint: kategori yang dipakai jurnal dengan deskripsi ini (terbaru dulu).
type CategoryHint struct {
	Description string
	Category    uuid.UUID
}

// ExistingKeys: subset keys yang sudah dipakai jurnal user (impor ulang terdeteksi di sini).
func (l *Ledger) ExistingKeys(ctx context.Context, user uuid.UUID, keys []string) (map[string]bool, error) {
	out := map[string]bool{}
	if len(keys) == 0 {
		return out, nil
	}
	rows, err := store.New(l.db).ExistingKeys(ctx, store.ExistingKeysParams{UserID: user, Keys: keys})
	if err != nil {
		return nil, mapErr(err)
	}
	for _, k := range rows {
		out[k] = true
	}
	return out, nil
}

// Movements: perubahan saldo akun dari jurnal normal yang belum dikoreksi, from..to inklusif.
// Dipakai untuk menandai baris impor yang mungkin sudah dicatat manual.
func (l *Ledger) Movements(ctx context.Context, user, account uuid.UUID, from, to time.Time) ([]Movement, error) {
	rows, err := store.New(l.db).AccountMovements(ctx, store.AccountMovementsParams{UserID: user, AccountID: account, FromDate: from, ToDate: to})
	if err != nil {
		return nil, mapErr(err)
	}
	out := make([]Movement, len(rows))
	for i, r := range rows {
		out[i] = Movement{Date: r.EntryDate, Amount: r.Amount}
	}
	return out, nil
}

// CategoryHints: pasangan deskripsi → kategori dari 500 jurnal normal terbaru, terbaru dulu.
func (l *Ledger) CategoryHints(ctx context.Context, user uuid.UUID) ([]CategoryHint, error) {
	rows, err := store.New(l.db).CategoryHints(ctx, user)
	if err != nil {
		return nil, mapErr(err)
	}
	out := make([]CategoryHint, len(rows))
	for i, r := range rows {
		out[i] = CategoryHint{Description: r.Description, Category: r.CategoryID}
	}
	return out, nil
}
