package reports

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"kira/services/api/internal/ledger"
)

// AverageMonths: jumlah bulan penuh terakhir (sebelum bulan asOf) yang dirata-ratakan.
const AverageMonths = 3

// MonthlyAverages: rata-rata per bulan (IDR, dibulatkan ke rupiah) atas AverageMonths bulan penuh.
type MonthlyAverages struct {
	Salary  decimal.Decimal // pendapatan bersubtipe gaji (dasar rasio cicilan)
	Income  decimal.Decimal // semua pendapatan
	Expense decimal.Decimal // semua beban, termasuk bunga
	From    time.Time       // awal periode (inklusif)
	To      time.Time       // akhir periode (inklusif)
}

// Averages menghitung rata-rata pendapatan & beban bulanan dari jurnal.
func (r *Reports) Averages(ctx context.Context, user uuid.UUID, asOf time.Time) (MonthlyAverages, error) {
	thisMonth := time.Date(asOf.Year(), asOf.Month(), 1, 0, 0, 0, 0, time.UTC)
	a := MonthlyAverages{From: thisMonth.AddDate(0, -AverageMonths, 0), To: thisMonth.AddDate(0, 0, -1)}
	flows, err := r.ledger.Flows(ctx, user, a.From, a.To)
	if err != nil {
		return a, err
	}
	for _, f := range flows {
		if f.Currency != Base {
			continue
		}
		switch f.Type {
		case ledger.Income:
			a.Income = a.Income.Add(f.Amount)
			if f.Subtype == "salary" {
				a.Salary = a.Salary.Add(f.Amount)
			}
		case ledger.Expense:
			a.Expense = a.Expense.Add(f.Amount)
		}
	}
	n := decimal.NewFromInt(AverageMonths)
	a.Salary, a.Income, a.Expense = a.Salary.Div(n).Round(0), a.Income.Div(n).Round(0), a.Expense.Div(n).Round(0)
	return a, nil
}
