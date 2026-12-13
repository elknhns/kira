// Package sim menyiapkan input engine simulasi (packages/engine) dari data nyata.
//
// Kartu modul
//
//   - Baseline(user, asOf): input engine untuk "kalau semuanya berjalan seperti sekarang":
//     dana likuid, tabungan bulanan, cicilan berjalan, tujuan, dan asumsi default bersumber.
//     Engine dijalankan di browser (WASM); di sini hanya data masuknya.
//   - Di sinilah desimal ledger berubah menjadi float64 untuk engine (satu-satunya tempat).
//   - Tabungan bulanan = rata-rata pendapatan − rata-rata beban − cicilan aktif per bulan
//     (3 bulan penuh terakhir). Bunga cicilan sudah termasuk beban, jadi perkiraannya
//     sedikit konservatif; dicatat di UI sebagai perkiraan.
//   - Boleh memanggil: reports (likuid & rata-rata), credit (cicilan), goals.
package sim

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"kira/services/api/internal/credit"
	"kira/services/api/internal/goals"
	"kira/services/api/internal/reports"
)

// Asumsi default. Sumbernya ditampilkan di UI; nilainya bisa diubah lewat slider.
var (
	DefaultInflation    = 0.025 // sasaran inflasi Bank Indonesia 2025–2027: 2,5% ±1%
	DefaultAnnualReturn = 0.06  // ilustrasi portofolio campuran, bukan janji imbal hasil
)

const DefaultHorizonMonths = 120

// Bentuk Input/Installment/Goal sama dengan JSON engine.Input (packages/engine/project.go).
// API sengaja tidak import engine dulu: service api di Vercel dibangun dari services/api saja.
type Input struct {
	StartMonth    string        `json:"start_month"`
	HorizonMonths int           `json:"horizon_months"`
	Liquid        float64       `json:"liquid"`
	MonthlySaving float64       `json:"monthly_saving"`
	MonthlyIncome float64       `json:"monthly_income"`
	AnnualReturn  float64       `json:"annual_return"`
	Inflation     float64       `json:"inflation"`
	Installments  []Installment `json:"installments"`
	Goals         []Goal        `json:"goals"`
	Events        []struct{}    `json:"events"`
}

type Installment struct {
	Name       string  `json:"name"`
	Monthly    float64 `json:"monthly"`
	MonthsLeft int     `json:"months_left"`
}

type Goal struct {
	ID              string  `json:"id"`
	Name            string  `json:"name"`
	Target          float64 `json:"target"`
	TargetMonth     *string `json:"target_month,omitempty"`
	InflationLinked bool    `json:"inflation_linked"`
}

// Baseline: input engine + angka asal (desimal) untuk ditampilkan apa adanya.
type Baseline struct {
	Input               Input
	AsOf                time.Time
	MonthlyIncome       decimal.Decimal
	MonthlyExpense      decimal.Decimal
	MonthlyInstallments decimal.Decimal
	AverageFrom         time.Time
	AverageTo           time.Time
	Goals               []goals.Goal
}

type Sim struct {
	reports *reports.Reports
	credit  *credit.Credit
	goals   *goals.Goals
}

func New(r *reports.Reports, c *credit.Credit, g *goals.Goals) *Sim {
	return &Sim{reports: r, credit: c, goals: g}
}

func toFloat(d decimal.Decimal) float64 { f, _ := d.Float64(); return f }

func (s *Sim) Baseline(ctx context.Context, user uuid.UUID, asOf time.Time) (Baseline, error) {
	nw, err := s.reports.NetWorth(ctx, user, asOf)
	if err != nil {
		return Baseline{}, err
	}
	avg, err := s.reports.Averages(ctx, user, asOf)
	if err != nil {
		return Baseline{}, err
	}
	insts, err := s.credit.Installments(ctx, user, asOf)
	if err != nil {
		return Baseline{}, err
	}
	gs, err := s.goals.List(ctx, user)
	if err != nil {
		return Baseline{}, err
	}

	b := Baseline{AsOf: asOf, MonthlyIncome: avg.Income, MonthlyExpense: avg.Expense, AverageFrom: avg.From, AverageTo: avg.To, Goals: gs}
	in := Input{
		StartMonth:    asOf.Format("2006-01"),
		HorizonMonths: DefaultHorizonMonths,
		Liquid:        toFloat(nw.Liquid.Round(0)),
		MonthlyIncome: toFloat(avg.Salary),
		AnnualReturn:  DefaultAnnualReturn,
		Inflation:     DefaultInflation,
		Installments:  []Installment{},
		Goals:         []Goal{},
		Events:        []struct{}{},
	}
	for _, i := range insts {
		if !i.Active() {
			continue
		}
		b.MonthlyInstallments = b.MonthlyInstallments.Add(i.Monthly)
		in.Installments = append(in.Installments, Installment{Name: i.Description, Monthly: toFloat(i.Monthly), MonthsLeft: int(i.Left)})
	}
	in.MonthlySaving = toFloat(avg.Income.Sub(avg.Expense).Sub(b.MonthlyInstallments))
	for _, g := range gs {
		goal := Goal{ID: g.EnvelopeID.String(), Name: g.Name, Target: toFloat(g.Target), InflationLinked: true}
		if g.TargetDate != nil {
			m := g.TargetDate.Format("2006-01")
			goal.TargetMonth = &m
		}
		in.Goals = append(in.Goals, goal)
	}
	b.Input = in
	return b, nil
}
