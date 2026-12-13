package reports

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"kira/services/api/internal/credit"
	"kira/services/api/internal/ledger"
)

type Zone string

const (
	ZoneOK     Zone = "ok"
	ZoneWarn   Zone = "warn"
	ZoneDanger Zone = "danger"
)

var (
	warnRatio   = decimal.RequireFromString("0.30")
	dangerRatio = decimal.RequireFromString("0.35")
)

type DebtAccount struct {
	Account      ledger.Account
	Terms        *credit.Terms
	Installments []credit.Installment
}

type Debts struct {
	Accounts            []DebtAccount
	Total               decimal.Decimal // IDR
	MonthlyInstallments decimal.Decimal // Σ cicilan aktif per bulan (IDR)
	MonthlyIncome       decimal.Decimal // rata-rata gaji 3 bulan penuh terakhir; nol = belum ada data
	Ratio               decimal.NullDecimal
	Zone                Zone            // kosong kalau rasio tidak bisa dihitung
	Headroom            decimal.Decimal // ruang cicilan sampai batas 30%; negatif = sudah lewat
}

// Debts merangkum utang, limit, cicilan, dan rasio cicilan pada tanggal asOf.
func (r *Reports) Debts(ctx context.Context, user uuid.UUID, asOf time.Time) (Debts, error) {
	accs, err := r.ledger.Accounts(ctx, user, ledger.Liability)
	if err != nil {
		return Debts{}, err
	}
	terms, err := r.credit.Terms(ctx, user)
	if err != nil {
		return Debts{}, err
	}
	insts, err := r.credit.Installments(ctx, user, asOf)
	if err != nil {
		return Debts{}, err
	}
	byAcc := map[uuid.UUID][]credit.Installment{}
	var d Debts
	for _, i := range insts {
		if !i.Active() {
			continue
		}
		byAcc[i.AccountID] = append(byAcc[i.AccountID], i)
		d.MonthlyInstallments = d.MonthlyInstallments.Add(i.Monthly)
	}
	for _, a := range accs {
		da := DebtAccount{Account: a, Installments: byAcc[a.ID]}
		if t, ok := terms[a.ID]; ok {
			da.Terms = &t
		}
		rate, _, err := r.market.Rate(ctx, a.Currency, Base, asOf)
		if err != nil {
			return Debts{}, err
		}
		d.Total = d.Total.Add(a.Balance.Mul(rate).Round(4))
		d.Accounts = append(d.Accounts, da)
	}

	thisMonth := time.Date(asOf.Year(), asOf.Month(), 1, 0, 0, 0, 0, time.UTC)
	flows, err := r.ledger.Flows(ctx, user, thisMonth.AddDate(0, -3, 0), thisMonth.AddDate(0, 0, -1))
	if err != nil {
		return Debts{}, err
	}
	salary := decimal.Zero
	for _, f := range flows {
		if f.Type == ledger.Income && f.Subtype == "salary" && f.Currency == Base {
			salary = salary.Add(f.Amount)
		}
	}
	d.MonthlyIncome = salary.Div(decimal.NewFromInt(3)).Round(0)
	d.Headroom = d.MonthlyIncome.Mul(warnRatio).Sub(d.MonthlyInstallments).Round(0)
	if d.MonthlyIncome.IsPositive() {
		ratio := d.MonthlyInstallments.Div(d.MonthlyIncome).Round(4)
		d.Ratio = decimal.NullDecimal{Decimal: ratio, Valid: true}
		switch {
		case ratio.GreaterThanOrEqual(dangerRatio):
			d.Zone = ZoneDanger
		case ratio.GreaterThanOrEqual(warnRatio):
			d.Zone = ZoneWarn
		default:
			d.Zone = ZoneOK
		}
	}
	return d, nil
}
