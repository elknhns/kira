// Package credit mengelola utang, limit, dan cicilan.
//
// Antarmuka: New, SetTerms, Terms.
// Invarian: limit hanya untuk akun liability milik user; limit >= 0.
// Error domain: ErrInvalidTerms.
// Boleh memanggil: ledger (kepemilikan & tipe akun), platform.
// Minggu 2: AddInstallment, Debts (sisa limit, rasio cicilan).
package credit

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shopspring/decimal"

	"kira/services/api/internal/credit/store"
	"kira/services/api/internal/ledger"
)

var ErrInvalidTerms = errors.New("credit: syarat kredit tidak valid")

type Terms struct {
	Limit        decimal.Decimal
	StatementDay int16 // 0 = tidak ada
	DueDay       int16
	MonthlyRate  decimal.NullDecimal // %/bulan
}

type Credit struct {
	q      *store.Queries
	ledger *ledger.Ledger
}

func New(db *pgxpool.Pool, l *ledger.Ledger) *Credit { return &Credit{q: store.New(db), ledger: l} }

// SetTerms menyimpan limit & tanggal tagihan untuk akun utang milik user.
func (c *Credit) SetTerms(ctx context.Context, user, account uuid.UUID, t Terms) error {
	if t.Limit.IsNegative() || t.StatementDay < 0 || t.StatementDay > 31 || t.DueDay < 0 || t.DueDay > 31 {
		return ErrInvalidTerms
	}
	accs, err := c.ledger.Accounts(ctx, user, ledger.Liability)
	if err != nil {
		return err
	}
	found := false
	for _, a := range accs {
		found = found || a.ID == account
	}
	if !found {
		return fmt.Errorf("%w: akun bukan utang milik user", ErrInvalidTerms)
	}
	return c.q.UpsertTerms(ctx, store.UpsertTermsParams{
		AccountID: account, CreditLimit: t.Limit,
		StatementDay: day(t.StatementDay), DueDay: day(t.DueDay), MonthlyRate: t.MonthlyRate,
	})
}

// Terms mengembalikan syarat kredit per akun milik user.
func (c *Credit) Terms(ctx context.Context, user uuid.UUID) (map[uuid.UUID]Terms, error) {
	rows, err := c.q.TermsForUser(ctx, user)
	if err != nil {
		return nil, err
	}
	out := make(map[uuid.UUID]Terms, len(rows))
	for _, r := range rows {
		out[r.AccountID] = Terms{Limit: r.CreditLimit, StatementDay: deref(r.StatementDay), DueDay: deref(r.DueDay), MonthlyRate: r.MonthlyRate}
	}
	return out, nil
}

func day(d int16) *int16 {
	if d == 0 {
		return nil
	}
	return &d
}

func deref(d *int16) int16 {
	if d == nil {
		return 0
	}
	return *d
}
