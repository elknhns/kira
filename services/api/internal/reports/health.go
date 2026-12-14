package reports

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

// HealthCheckID: satu pemeriksaan di cek kesehatan keuangan.
type HealthCheckID string

const (
	CheckEmergencyFund     HealthCheckID = "emergency_fund"
	CheckInstallmentRatio  HealthCheckID = "installment_ratio"
	CheckSavingsRate       HealthCheckID = "savings_rate"
	CheckCreditUtilization HealthCheckID = "credit_utilization"
)

// HealthUnit: satuan Value. Months = jumlah bulan, Ratio = pecahan (0.25 = 25%).
type HealthUnit string

const (
	UnitMonths HealthUnit = "months"
	UnitRatio  HealthUnit = "ratio"
)

// HealthCheck: Value = Numerator ÷ Denominator (dibulatkan 4 desimal), Zone dari ambang.
// Value & Zone kosong (Valid=false / "") bila penyebutnya nol (belum ada data).
type HealthCheck struct {
	ID                     HealthCheckID
	Unit                   HealthUnit
	Value                  decimal.NullDecimal
	Zone                   Zone
	Numerator, Denominator decimal.Decimal // IDR
	// OK & Warn: ambang zona. HigherIsBetter: Value ≥ OK → aman (dana darurat, tabungan);
	// selain itu Value < OK → aman (rasio cicilan, pemakaian limit).
	OK, Warn       decimal.Decimal
	HigherIsBetter bool
}

type Health struct {
	AsOf   time.Time
	Checks []HealthCheck
}

// Ambang cek kesehatan. Aturan praktis yang umum dipakai perencana keuangan di Indonesia;
// ditampilkan di UI sebagai patokan, bukan aturan baku.
var (
	emergencyOK, emergencyWarn = decimal.NewFromInt(6), decimal.NewFromInt(3)                         // bulan pengeluaran
	savingsOK, savingsWarn     = decimal.RequireFromString("0.20"), decimal.RequireFromString("0.10") // dari pendapatan
	utilOK, utilWarn           = decimal.RequireFromString("0.30"), decimal.RequireFromString("0.50") // dari limit
)

// Health menjalankan empat pemeriksaan pada tanggal asOf (rata-rata = 3 bulan penuh terakhir):
//   - dana darurat: dana likuid ÷ (rata-rata pengeluaran + cicilan aktif per bulan);
//   - rasio cicilan: sama dengan Debts;
//   - rasio tabungan: (pendapatan − pengeluaran − cicilan) ÷ pendapatan, yaitu uang yang
//     benar-benar tersisa (pokok cicilan bukan beban di jurnal, tapi tetap uang keluar);
//   - pemakaian limit kartu kredit/paylater: saldo ÷ limit.
func (r *Reports) Health(ctx context.Context, user uuid.UUID, asOf time.Time) (Health, error) {
	nw, err := r.NetWorth(ctx, user, asOf)
	if err != nil {
		return Health{}, err
	}
	avg, err := r.Averages(ctx, user, asOf)
	if err != nil {
		return Health{}, err
	}
	d, err := r.Debts(ctx, user, asOf)
	if err != nil {
		return Health{}, err
	}
	var used, limit decimal.Decimal
	for _, a := range d.Accounts {
		if a.Terms == nil || !a.Terms.Limit.IsPositive() {
			continue
		}
		rate, _, err := r.market.Rate(ctx, a.Account.Currency, Base, asOf)
		if err != nil {
			return Health{}, err
		}
		used = used.Add(a.Account.Balance.Mul(rate))
		limit = limit.Add(a.Terms.Limit.Mul(rate))
	}

	outflow := avg.Expense.Add(d.MonthlyInstallments)
	h := Health{AsOf: asOf}
	h.Checks = append(h.Checks,
		check(CheckEmergencyFund, UnitMonths, nw.Liquid, outflow, emergencyOK, emergencyWarn, true),
		check(CheckInstallmentRatio, UnitRatio, d.MonthlyInstallments, d.MonthlyIncome, warnRatio, dangerRatio, false),
		check(CheckSavingsRate, UnitRatio, avg.Income.Sub(outflow), avg.Income, savingsOK, savingsWarn, true),
		check(CheckCreditUtilization, UnitRatio, used.Round(4), limit.Round(4), utilOK, utilWarn, false),
	)
	return h, nil
}

func check(id HealthCheckID, unit HealthUnit, num, den, ok, warn decimal.Decimal, higherIsBetter bool) HealthCheck {
	c := HealthCheck{ID: id, Unit: unit, Numerator: num, Denominator: den, OK: ok, Warn: warn, HigherIsBetter: higherIsBetter}
	if !den.IsPositive() {
		return c
	}
	v := num.Div(den).Round(4)
	c.Value = decimal.NullDecimal{Decimal: v, Valid: true}
	switch {
	case higherIsBetter && v.GreaterThanOrEqual(ok), !higherIsBetter && v.LessThan(ok):
		c.Zone = ZoneOK
	case higherIsBetter && v.GreaterThanOrEqual(warn), !higherIsBetter && v.LessThan(warn):
		c.Zone = ZoneWarn
	default:
		c.Zone = ZoneDanger
	}
	return c
}
