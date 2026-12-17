// Package app merakit semua modul menjadi satu http.Handler. Dipakai oleh
// cmd/api (server lokal / container) dan adapter Vercel Function.
package app

import (
	"context"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"

	"kira/services/api/internal/aiquota"
	"kira/services/api/internal/auth"
	"kira/services/api/internal/budget"
	"kira/services/api/internal/credit"
	"kira/services/api/internal/feedback"
	"kira/services/api/internal/goals"
	"kira/services/api/internal/httpapi"
	"kira/services/api/internal/importer"
	"kira/services/api/internal/ledger"
	"kira/services/api/internal/market"
	"kira/services/api/internal/platform"
	"kira/services/api/internal/privacy"
	"kira/services/api/internal/profile"
	"kira/services/api/internal/reports"
	"kira/services/api/internal/sim"
)

type App struct {
	DB       *pgxpool.Pool
	Ledger   *ledger.Ledger
	Market   *market.Market
	Credit   *credit.Credit
	Reports  *reports.Reports
	Goals    *goals.Goals
	Sim      *sim.Sim
	Budget   *budget.Budget
	Quota    *aiquota.Quota
	Feedback *feedback.Feedback
	Profile  *profile.Profile
	Importer *importer.Importer
	Privacy  *privacy.Privacy
	Handler  http.Handler
}

func New(ctx context.Context, cfg platform.Config) (*App, error) {
	db, err := platform.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		return nil, err
	}
	a := &App{DB: db, Ledger: ledger.New(db), Market: market.New(db)}
	a.Credit = credit.New(db, a.Ledger)
	a.Reports = reports.New(a.Ledger, a.Market, a.Credit)
	a.Goals = goals.New(db, a.Ledger)
	a.Sim = sim.New(a.Reports, a.Credit, a.Goals)
	a.Budget = budget.New(db, a.Ledger)
	a.Quota = aiquota.New(db, aiquota.Limits{
		Demo: cfg.DemoUserID, PerClientDaily: cfg.AIPerClientDaily, PerUserDaily: cfg.AIPerUserDaily,
		UserMonthlyBudget: cfg.AIUserMonthlyBudget, TotalDaily: cfg.AITotalDaily, MonthlyBudget: cfg.AIMonthlyBudget,
	})
	// Feedback: cukup untuk pengunjung sungguhan, terlalu sedikit untuk dijadikan tempat sampah.
	a.Feedback = feedback.New(db, feedback.Limits{PerClientDaily: 5, TotalDaily: 300})
	a.Profile = profile.New(db, a.Ledger, a.Budget)
	a.Importer = importer.New(db, a.Ledger)
	a.Privacy = privacy.New(db)
	a.Handler = httpapi.Router(httpapi.Deps{
		DB: db, Ledger: a.Ledger, Credit: a.Credit, Reports: a.Reports, Goals: a.Goals, Sim: a.Sim,
		Budget: a.Budget, Market: a.Market, Quota: a.Quota, Feedback: a.Feedback, Profile: a.Profile, Importer: a.Importer, Privacy: a.Privacy, Auth: auth.New(db), DemoUserID: cfg.DemoUserID, JobsSecret: cfg.JobsSecret,
	})
	return a, nil
}
