// Package market menyimpan data pasar eksternal: kurs (dan nanti BI rate, berita).
//
// Antarmuka: New, PutRate, Rate.
// Invarian: kurs selalu > 0; Rate mengembalikan kurs terakhir pada atau sebelum tanggal yang diminta.
// Error domain: ErrRateUnavailable.
// Test: task test:api -- ./internal/market/...
package market

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shopspring/decimal"

	"kira/services/api/internal/market/store"
)

var ErrRateUnavailable = errors.New("market: kurs tidak tersedia")

type Market struct{ q *store.Queries }

func New(db *pgxpool.Pool) *Market { return &Market{q: store.New(db)} }

// PutRate menyimpan kurs base→quote untuk satu tanggal (menimpa kalau sudah ada).
func (m *Market) PutRate(ctx context.Context, base, quote string, date time.Time, rate decimal.Decimal, source string) error {
	if !rate.IsPositive() {
		return errors.New("market: kurs harus > 0")
	}
	return m.q.UpsertRate(ctx, store.UpsertRateParams{Base: base, Quote: quote, RateDate: date, Rate: rate, Source: source})
}

// Rate mengembalikan kurs base→quote terakhir pada atau sebelum date, beserta tanggal kursnya.
// Mata uang yang sama selalu berkurs 1.
func (m *Market) Rate(ctx context.Context, base, quote string, date time.Time) (decimal.Decimal, time.Time, error) {
	if base == quote {
		return decimal.NewFromInt(1), date, nil
	}
	r, err := m.q.RateOnOrBefore(ctx, store.RateOnOrBeforeParams{Base: base, Quote: quote, RateDate: date})
	if errors.Is(err, pgx.ErrNoRows) {
		return decimal.Zero, time.Time{}, ErrRateUnavailable
	}
	if err != nil {
		return decimal.Zero, time.Time{}, err
	}
	return r.Rate, r.RateDate, nil
}
