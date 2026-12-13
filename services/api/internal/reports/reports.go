// Package reports membuat ringkasan baca-saja untuk UI dan AI. Tidak menulis apa pun.
//
// Antarmuka: New, NetWorth.
// Aturan: semua nilai dikonversi ke IDR memakai kurs terakhir pada atau sebelum tanggal laporan.
// Boleh memanggil: ledger, market (dan nanti budget, goals, credit).
// Minggu 2: seri kekayaan bersih bulanan, Cashflow (Sankey), Health.
package reports

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"kira/services/api/internal/ledger"
	"kira/services/api/internal/market"
)

const Base = "IDR"

// liquidSubtypes: aset yang bisa dicairkan dalam hitungan hari.
var liquidSubtypes = map[string]bool{"bank": true, "ewallet": true, "money_market_fund": true}

type Rate struct {
	Base, Quote string
	Rate        decimal.Decimal
	Date        time.Time
}

type NetWorth struct {
	AsOf                             time.Time
	Assets, Liabilities, Net, Liquid decimal.Decimal // IDR
	Rates                            []Rate
}

type Reports struct {
	ledger *ledger.Ledger
	market *market.Market
}

func New(l *ledger.Ledger, m *market.Market) *Reports { return &Reports{ledger: l, market: m} }

// NetWorth menghitung aset − utang dalam IDR pada tanggal asOf.
func (r *Reports) NetWorth(ctx context.Context, user uuid.UUID, asOf time.Time) (NetWorth, error) {
	accs, err := r.ledger.Accounts(ctx, user, ledger.Asset, ledger.Liability)
	if err != nil {
		return NetWorth{}, err
	}
	nw := NetWorth{AsOf: asOf}
	rates := map[string]decimal.Decimal{}
	for _, a := range accs {
		rate, ok := rates[a.Currency]
		if !ok {
			var date time.Time
			rate, date, err = r.market.Rate(ctx, a.Currency, Base, asOf)
			if err != nil {
				return NetWorth{}, err
			}
			rates[a.Currency] = rate
			if a.Currency != Base {
				nw.Rates = append(nw.Rates, Rate{Base: a.Currency, Quote: Base, Rate: rate, Date: date})
			}
		}
		idr := a.Balance.Mul(rate).Round(4)
		if a.Type == ledger.Asset {
			nw.Assets = nw.Assets.Add(idr)
			if liquidSubtypes[a.Subtype] {
				nw.Liquid = nw.Liquid.Add(idr)
			}
		} else {
			nw.Liabilities = nw.Liabilities.Add(idr)
		}
	}
	nw.Net = nw.Assets.Sub(nw.Liabilities)
	return nw, nil
}
