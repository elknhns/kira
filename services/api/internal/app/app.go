// Package app merakit semua modul menjadi satu http.Handler. Dipakai oleh
// cmd/api (server lokal / container) dan adapter Vercel Function.
package app

import (
	"context"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"

	"kira/services/api/internal/credit"
	"kira/services/api/internal/httpapi"
	"kira/services/api/internal/ledger"
	"kira/services/api/internal/market"
	"kira/services/api/internal/platform"
	"kira/services/api/internal/reports"
)

type App struct {
	DB      *pgxpool.Pool
	Ledger  *ledger.Ledger
	Market  *market.Market
	Credit  *credit.Credit
	Reports *reports.Reports
	Handler http.Handler
}

func New(ctx context.Context, cfg platform.Config) (*App, error) {
	db, err := platform.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		return nil, err
	}
	a := &App{DB: db, Ledger: ledger.New(db), Market: market.New(db)}
	a.Credit = credit.New(db, a.Ledger)
	a.Reports = reports.New(a.Ledger, a.Market, a.Credit)
	a.Handler = httpapi.Router(httpapi.Deps{DB: db, Ledger: a.Ledger, Credit: a.Credit, Reports: a.Reports, DemoUserID: cfg.DemoUserID})
	return a, nil
}
