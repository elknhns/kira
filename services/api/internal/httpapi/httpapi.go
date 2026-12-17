// Package httpapi adalah pintu HTTP: tipis, tanpa logika bisnis.
// Tugasnya: decode request → panggil modul → encode respons, dan memetakan
// error domain ke RFC 9457 problem+json.
//
// Kontrak: packages/api-spec/openapi.yaml. Tipe di api.gen.go di-generate
// dari situ (`task gen`); jangan diedit manual.
//
// Auth: setiap request /v1 wajib membawa JWT dari Next.js (Authorization: Bearer).
// Pengunjung tanpa sesi mendapat token dengan sub = user demo; user demo hanya-baca
// (lihat errDemoReadOnly). /healthz terbuka, /internal/jobs memakai JobsSecret.
package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/getsentry/sentry-go"
	sentryhttp "github.com/getsentry/sentry-go/http"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	openapi_types "github.com/oapi-codegen/runtime/types"

	"kira/packages/engine"
	"kira/services/api/internal/aiquota"
	"kira/services/api/internal/budget"
	"kira/services/api/internal/credit"
	"kira/services/api/internal/feedback"
	"kira/services/api/internal/goals"
	"kira/services/api/internal/importer"
	"kira/services/api/internal/ledger"
	"kira/services/api/internal/market"
	"kira/services/api/internal/privacy"
	"kira/services/api/internal/profile"
	"kira/services/api/internal/reports"
	"kira/services/api/internal/sim"
)

type Deps struct {
	DB         *pgxpool.Pool
	Ledger     *ledger.Ledger
	Credit     *credit.Credit
	Reports    *reports.Reports
	Goals      *goals.Goals
	Sim        *sim.Sim
	Budget     *budget.Budget
	Market     *market.Market
	Quota      *aiquota.Quota
	Feedback   *feedback.Feedback
	Profile    *profile.Profile
	Importer   *importer.Importer
	Privacy    *privacy.Privacy
	Auth       Authenticator
	DemoUserID uuid.UUID
	JobsSecret string // kosong = endpoint /internal/jobs mati
	Now        func() time.Time
}

type server struct{ Deps }

type ctxKey struct{}

// Authenticator memetakan bearer token ke user id (auth.Verifier; test memakai kunci sendiri).
type Authenticator interface {
	Verify(ctx context.Context, token string) (uuid.UUID, error)
}

// Router mengembalikan http.Handler standar, jadi bisa dipasang di Vercel Function maupun container.
func Router(d Deps) http.Handler {
	if d.Now == nil {
		d.Now = time.Now
	}
	s := &server{d}
	r := chi.NewRouter()
	// sentryhttp mencatat panic lalu melempar ulang ke Recoverer (yang membalas 500).
	r.Use(middleware.RequestID, middleware.Recoverer, sentryhttp.New(sentryhttp.Options{Repanic: true}).Handle)
	r.Get("/healthz", s.healthz)
	r.Route("/v1", func(r chi.Router) {
		r.Use(s.authenticate)
		r.Get("/me", s.getMe)
		r.Delete("/me", s.deleteMe)
		r.Get("/me/export", s.exportMe)
		r.Post("/onboarding", s.completeOnboarding)
		r.Get("/accounts", s.listAccounts)
		r.Post("/accounts", s.createAccount)
		r.Get("/accounts/{id}", s.getAccount)
		r.Patch("/accounts/{id}", s.renameAccount)
		r.Post("/accounts/{id}/archive", s.archiveAccount)
		r.Get("/entries", s.listEntries)
		r.Post("/entries", s.recordTransaction)
		r.Post("/entries/{id}/reverse", s.reverseEntry)
		r.Get("/categories", s.listCategories)
		r.Post("/categories", s.createCategory)
		r.Post("/imports/preview", s.previewImport)
		r.Post("/imports/commit", s.commitImport)
		r.Get("/imports/profiles/{account_id}", s.getImportProfile)
		r.Get("/debts", s.getDebts)
		r.Get("/goals", s.listGoals)
		r.Get("/simulation/baseline", s.simulationBaseline)
		r.Post("/simulation/run", s.runSimulation)
		r.Post("/simulation/monte-carlo", s.runMonteCarlo)
		r.Post("/ai/quota", s.takeAiQuota)
		r.Post("/ai/usage", s.recordAiUsage)
		r.Post("/feedback", s.submitFeedback)
		r.Get("/reports/net-worth", s.netWorth)
		r.Get("/reports/health", s.financialHealth)
		r.Get("/reports/cashflow", s.cashflow)
		r.Get("/envelopes", s.listEnvelopes)
		r.Post("/envelopes", s.createEnvelope)
		r.Put("/envelopes/order", s.reorderEnvelopes)
		r.Post("/envelopes/moves", s.moveEnvelopeFunds)
		r.Patch("/envelopes/{id}", s.renameEnvelope)
		r.Post("/envelopes/{id}/archive", s.archiveEnvelope)
		r.Put("/envelopes/{id}/budget", s.setEnvelopeBudget)
		r.Get("/rules", s.listRules)
		r.Post("/rules", s.createRule)
		r.Put("/rules/{id}", s.updateRule)
		r.Post("/rules/{id}/runs/{run_id}/undo", s.undoRuleRun)
		r.Post("/rules/{id}/preview", s.previewRule)
		r.Post("/rules/{id}/run", s.runRule)
		r.Get("/market", s.getMarket)
		r.Get("/news", s.listNews)
	})
	r.Post("/internal/jobs/{job}", s.runJob)
	r.NotFound(func(w http.ResponseWriter, _ *http.Request) {
		writeProblem(w, http.StatusNotFound, "NOT_FOUND", "Endpoint tidak ditemukan", "")
	})
	return r
}

func (s *server) authenticate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		if !ok || token == "" {
			writeProblem(w, http.StatusUnauthorized, "UNAUTHENTICATED", "Token tidak ada", "")
			return
		}
		user, err := s.Auth.Verify(r.Context(), token)
		if err != nil {
			slog.InfoContext(r.Context(), "kira: token ditolak", "err", err)
			writeProblem(w, http.StatusUnauthorized, "UNAUTHENTICATED", "Token tidak valid", "")
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), ctxKey{}, user)))
	})
}

func userFrom(r *http.Request) uuid.UUID { return r.Context().Value(ctxKey{}).(uuid.UUID) }

func (s *server) healthz(w http.ResponseWriter, r *http.Request) {
	if err := s.DB.Ping(r.Context()); err != nil {
		writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, Health{Status: "ok"})
}

func (s *server) listAccounts(w http.ResponseWriter, r *http.Request) {
	types := []ledger.AccountType{ledger.Asset, ledger.Liability}
	if q := r.URL.Query().Get("type"); q != "" {
		types = types[:0]
		for _, t := range strings.Split(q, ",") {
			types = append(types, ledger.AccountType(strings.TrimSpace(t)))
		}
	}
	user := userFrom(r)
	accs, err := s.Ledger.Accounts(r.Context(), user, types...)
	if err != nil {
		writeError(w, r, err)
		return
	}
	terms, err := s.Credit.Terms(r.Context(), user)
	if err != nil {
		writeError(w, r, err)
		return
	}
	out := AccountList{Accounts: make([]Account, 0, len(accs))}
	for _, a := range accs {
		var t *credit.Terms
		if tt, ok := terms[a.ID]; ok {
			t = &tt
		}
		out.Accounts = append(out.Accounts, toAccount(a, t))
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *server) netWorth(w http.ResponseWriter, r *http.Request) {
	today := s.today()
	months, err := intParam(r, "months", 12, 1, 36)
	if err != nil {
		writeError(w, r, err)
		return
	}
	nw, err := s.Reports.NetWorth(r.Context(), userFrom(r), today)
	if err != nil {
		writeError(w, r, err)
		return
	}
	series, err := s.Reports.NetWorthSeries(r.Context(), userFrom(r), months, today)
	if err != nil {
		writeError(w, r, err)
		return
	}
	out := NetWorth{
		AsOf: openapi_types.Date{Time: nw.AsOf}, Currency: reports.Base,
		Assets: nw.Assets.StringFixed(4), Liabilities: nw.Liabilities.StringFixed(4),
		NetWorth: nw.Net.StringFixed(4), Liquid: nw.Liquid.StringFixed(4), Rates: []FxRate{},
		Points: make([]NetWorthPoint, 0, len(series)),
	}
	for _, p := range series {
		out.Points = append(out.Points, NetWorthPoint{
			Date: openapi_types.Date{Time: p.Date}, Assets: p.Assets.StringFixed(4),
			Liabilities: p.Liabilities.StringFixed(4), NetWorth: p.Net.StringFixed(4),
		})
	}
	for _, rt := range nw.Rates {
		out.Rates = append(out.Rates, FxRate{Base: Currency(rt.Base), Quote: Currency(rt.Quote), Rate: rt.Rate.String(), RateDate: openapi_types.Date{Time: rt.Date}})
	}
	writeJSON(w, http.StatusOK, out)
}

func optDay(d int16) *int {
	if d == 0 {
		return nil
	}
	v := int(d)
	return &v
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeProblem(w http.ResponseWriter, status int, code, title, detail string) {
	p := Problem{Type: "about:blank", Title: title, Status: status, Code: code}
	if detail != "" {
		p.Detail = &detail
	}
	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(p)
}

// writeError memetakan error domain ke status HTTP + code yang stabil.
func writeError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, ledger.ErrUnbalanced):
		writeProblem(w, http.StatusUnprocessableEntity, "ENTRY_UNBALANCED", "Jurnal tidak seimbang", "")
	case errors.Is(err, ledger.ErrCurrencyMismatch):
		writeProblem(w, http.StatusUnprocessableEntity, "CURRENCY_MISMATCH", "Mata uang tidak cocok", "")
	case errors.Is(err, ledger.ErrNotFound), errors.Is(err, errNotFound):
		writeProblem(w, http.StatusNotFound, "NOT_FOUND", "Data tidak ditemukan", "")
	case errors.Is(err, ledger.ErrAccountNotEmpty):
		writeProblem(w, http.StatusConflict, "ACCOUNT_NOT_EMPTY", "Saldo akun belum nol", "Pindahkan atau habiskan saldonya dulu, lalu arsipkan.")
	case errors.Is(err, ledger.ErrEnvelopeNotEmpty):
		writeProblem(w, http.StatusConflict, "ENVELOPE_NOT_EMPTY", "Saldo amplop belum nol", "Pindahkan saldonya ke amplop lain dulu, lalu arsipkan.")
	case errors.Is(err, budget.ErrEnvelopeInUse):
		writeProblem(w, http.StatusConflict, "ENVELOPE_IN_USE", "Amplop dipakai aturan gajian", err.Error())
	case errors.Is(err, ledger.ErrAccountClosed):
		writeProblem(w, http.StatusConflict, "ACCOUNT_ARCHIVED", "Akun sudah diarsipkan", "")
	case errors.Is(err, ledger.ErrAlreadyReversed):
		writeProblem(w, http.StatusConflict, "ALREADY_REVERSED", "Jurnal sudah dikoreksi", "")
	case errors.Is(err, errDemoReadOnly):
		writeProblem(w, http.StatusForbidden, "DEMO_READ_ONLY", "Akun demo hanya-baca", "Dry-run dan simulasi tetap bisa dipakai.")
	case errors.Is(err, budget.ErrTriggerNotFound):
		writeProblem(w, http.StatusNotFound, "TRIGGER_NOT_FOUND", "Jurnal gaji tidak ditemukan", "")
	case errors.Is(err, ledger.ErrInvalidEntry), errors.Is(err, credit.ErrInvalidTerms), errors.Is(err, goals.ErrGoalInvalid), errors.Is(err, budget.ErrInvalidRule), errors.Is(err, errBadParam),
		errors.Is(err, engine.ErrInvalidInput), errors.Is(err, aiquota.ErrInvalidUsage), errors.Is(err, feedback.ErrInvalid),
		errors.Is(err, profile.ErrInvalid), errors.Is(err, importer.ErrInvalid):
		writeProblem(w, http.StatusBadRequest, "INVALID_REQUEST", "Permintaan tidak valid", err.Error())
	case errors.Is(err, feedback.ErrDailyLimit):
		writeProblem(w, http.StatusTooManyRequests, "FEEDBACK_DAILY_LIMIT", "Batas feedback hari ini tercapai", "")
	case errors.Is(err, aiquota.ErrDailyLimit):
		writeProblem(w, http.StatusTooManyRequests, "AI_DAILY_LIMIT", "Batas pesan AI hari ini tercapai", "")
	case errors.Is(err, aiquota.ErrBudgetExhausted):
		writeProblem(w, http.StatusTooManyRequests, "AI_BUDGET_EXHAUSTED", "Kuota AI bulan ini habis", "")
	case errors.Is(err, aiquota.ErrUserBudgetExhausted):
		writeProblem(w, http.StatusTooManyRequests, "AI_MONTHLY_LIMIT", "Jatah AI kamu bulan ini habis", "")
	case errors.Is(err, market.ErrRateUnavailable):
		writeProblem(w, http.StatusServiceUnavailable, "RATE_UNAVAILABLE", "Kurs belum tersedia", "")
	default:
		slog.ErrorContext(r.Context(), "request gagal", "err", err, "path", r.URL.Path, "request_id", middleware.GetReqID(r.Context()))
		captureError(r, err)
		writeProblem(w, http.StatusInternalServerError, "INTERNAL", "Terjadi kesalahan", "")
	}
}

// captureError mengirim error 5xx ke Sentry (no-op tanpa SENTRY_DSN), dengan request ID untuk
// dicocokkan ke log. Error 4xx adalah perilaku normal dan tidak dikirim.
func captureError(r *http.Request, err error) {
	hub := sentry.GetHubFromContext(r.Context())
	if hub == nil {
		hub = sentry.CurrentHub()
	}
	hub.WithScope(func(scope *sentry.Scope) {
		scope.SetTag("request_id", middleware.GetReqID(r.Context()))
		if rc := chi.RouteContext(r.Context()); rc != nil {
			scope.SetTag("route", rc.RoutePattern()) // pola (/v1/accounts/{id}), bukan path berisi ID
		}
		hub.CaptureException(err)
	})
}
