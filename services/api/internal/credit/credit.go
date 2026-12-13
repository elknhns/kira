// Package credit mengelola utang, limit, dan cicilan.
//
// Antarmuka: New, SetTerms, Terms, AddInstallment, Installments.
// Invarian: limit & cicilan hanya untuk akun liability milik user; limit >= 0;
// cicilan punya tenor > 0 dan nominal bulanan > 0.
// Aturan: cicilan bulan berjalan dianggap sudah dibayar (Paid termasuk bulan asOf).
// Error domain: ErrInvalidTerms.
// Boleh memanggil: ledger (kepemilikan & tipe akun), platform.
package credit

import (
	"context"
	"errors"
	"fmt"
	"time"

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
	if err := c.ownLiability(ctx, user, account); err != nil {
		return err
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

func (c *Credit) ownLiability(ctx context.Context, user, account uuid.UUID) error {
	accs, err := c.ledger.Accounts(ctx, user, ledger.Liability)
	if err != nil {
		return err
	}
	for _, a := range accs {
		if a.ID == account {
			return nil
		}
	}
	return fmt.Errorf("%w: akun bukan utang milik user", ErrInvalidTerms)
}

// NewInstallment: cicilan (termasuk 0%) atau KTA. StartMonth = bulan pembayaran pertama.
type NewInstallment struct {
	AccountID   uuid.UUID
	Description string
	Principal   decimal.Decimal
	Monthly     decimal.Decimal
	TenorMonths int16
	StartMonth  time.Time
}

type Installment struct {
	ID          uuid.UUID
	AccountID   uuid.UUID
	Description string
	Principal   decimal.Decimal
	Monthly     decimal.Decimal
	TenorMonths int16
	StartMonth  time.Time
	Paid        int16           // jumlah bulan yang sudah lewat, termasuk bulan asOf
	Left        int16           // sisa bulan
	Remaining   decimal.Decimal // Monthly × Left
}

// Active: masih ada sisa cicilan dan pembayaran pertama sudah dimulai.
func (i Installment) Active() bool { return i.Left > 0 && i.Paid > 0 }

// AddInstallment mencatat cicilan untuk akun utang milik user.
func (c *Credit) AddInstallment(ctx context.Context, user uuid.UUID, n NewInstallment) (uuid.UUID, error) {
	if n.Description == "" || n.TenorMonths <= 0 || !n.Monthly.IsPositive() || n.Principal.IsNegative() || n.StartMonth.IsZero() {
		return uuid.Nil, ErrInvalidTerms
	}
	if err := c.ownLiability(ctx, user, n.AccountID); err != nil {
		return uuid.Nil, err
	}
	return c.q.InsertInstallment(ctx, store.InsertInstallmentParams{
		AccountID: n.AccountID, Description: n.Description, Principal: n.Principal,
		MonthlyAmount: n.Monthly, TenorMonths: n.TenorMonths, StartMonth: firstOfMonth(n.StartMonth),
	})
}

// Installments mengembalikan semua cicilan user dengan progres pada tanggal asOf.
func (c *Credit) Installments(ctx context.Context, user uuid.UUID, asOf time.Time) ([]Installment, error) {
	rows, err := c.q.InstallmentsForUser(ctx, user)
	if err != nil {
		return nil, err
	}
	out := make([]Installment, len(rows))
	for i, r := range rows {
		out[i] = progress(Installment{
			ID: r.ID, AccountID: r.AccountID, Description: r.Description, Principal: r.Principal,
			Monthly: r.MonthlyAmount, TenorMonths: r.TenorMonths, StartMonth: r.StartMonth,
		}, asOf)
	}
	return out, nil
}

func progress(i Installment, asOf time.Time) Installment {
	start, now := firstOfMonth(i.StartMonth), firstOfMonth(asOf)
	paid := (now.Year()-start.Year())*12 + int(now.Month()-start.Month()) + 1
	paid = max(0, min(paid, int(i.TenorMonths)))
	i.Paid = int16(paid)
	i.Left = i.TenorMonths - i.Paid
	i.Remaining = i.Monthly.Mul(decimal.NewFromInt(int64(i.Left)))
	return i
}

func firstOfMonth(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, time.UTC)
}
