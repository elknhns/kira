package reports

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"kira/services/api/internal/ledger"
)

// NetWorthPoint adalah kekayaan bersih (IDR) pada satu tanggal.
type NetWorthPoint struct {
	Date                     time.Time
	Assets, Liabilities, Net decimal.Decimal
}

// NetWorthSeries mengembalikan titik akhir bulan untuk `months` bulan sebelum bulan asOf,
// ditambah titik asOf sendiri. Tiap titik memakai kurs yang berlaku pada tanggalnya.
func (r *Reports) NetWorthSeries(ctx context.Context, user uuid.UUID, months int, asOf time.Time) ([]NetWorthPoint, error) {
	months = max(1, min(months, 36))
	first := time.Date(asOf.Year(), asOf.Month(), 1, 0, 0, 0, 0, time.UTC)
	dates := make([]time.Time, 0, months+1)
	for i := months; i >= 1; i-- {
		dates = append(dates, first.AddDate(0, -i+1, -1)) // hari terakhir bulan ke-i sebelum bulan asOf
	}
	dates = append(dates, asOf)
	balances, err := r.ledger.BalancesAt(ctx, user, dates)
	if err != nil {
		return nil, err
	}
	out := make([]NetWorthPoint, 0, len(dates))
	for _, d := range dates {
		pt := NetWorthPoint{Date: d}
		rates := map[string]decimal.Decimal{}
		for _, b := range balances[d] {
			rate, ok := rates[b.Currency]
			if !ok {
				if rate, _, err = r.market.Rate(ctx, b.Currency, Base, d); err != nil {
					return nil, err
				}
				rates[b.Currency] = rate
			}
			idr := b.Balance.Mul(rate).Round(4)
			if b.Type == ledger.Asset {
				pt.Assets = pt.Assets.Add(idr)
			} else {
				pt.Liabilities = pt.Liabilities.Add(idr)
			}
		}
		pt.Net = pt.Assets.Sub(pt.Liabilities)
		out = append(out, pt)
	}
	return out, nil
}
