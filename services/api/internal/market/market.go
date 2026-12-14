// Package market menyimpan data pasar eksternal: kurs, BI rate, dan berita.
//
// Kartu modul
//
//   - Kurs: PutRate, Rate (terakhir pada/sebelum tanggal), Latest. RefreshFX mengambil
//     kurs referensi ECB (EUR-based) dan menyimpan USD/IDR hasil hitung silang.
//   - BI rate: PutPolicyRate (diisi manual lewat cmd/birate setelah RDG BI), PolicyRate.
//   - Berita: RefreshNews mengambil RSS media Indonesia; yang disimpan hanya judul,
//     cuplikan pendek (HTML dibuang, maksimal ±220 karakter) dan link ke sumber,
//     tidak pernah isi artikel. News mengembalikan yang terbaru.
//   - Invarian: kurs selalu > 0; satu URL berita = satu baris.
//   - Error domain: ErrRateUnavailable, ErrPolicyRateUnavailable.
//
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

var (
	ErrRateUnavailable       = errors.New("market: kurs tidak tersedia")
	ErrPolicyRateUnavailable = errors.New("market: BI rate belum diisi")
)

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

// Quote adalah kurs terakhir yang tersimpan beserta tanggal dan sumbernya.
type Quote struct {
	Rate   decimal.Decimal
	Date   time.Time
	Source string
}

// Latest mengembalikan kurs base→quote terakhir yang tersimpan.
func (m *Market) Latest(ctx context.Context, base, quote string) (Quote, error) {
	r, err := m.q.LatestRate(ctx, store.LatestRateParams{Base: base, Quote: quote})
	if errors.Is(err, pgx.ErrNoRows) {
		return Quote{}, ErrRateUnavailable
	}
	if err != nil {
		return Quote{}, err
	}
	return Quote{Rate: r.Rate, Date: r.RateDate, Source: r.Source}, nil
}

// BIRate adalah kunci BI-Rate di market.policy_rates.
const BIRate = "BI_RATE"

type PolicyRate struct {
	Pct           decimal.Decimal
	EffectiveDate time.Time
	SourceURL     string
}

func (m *Market) PutPolicyRate(ctx context.Context, key string, effective time.Time, pct decimal.Decimal, sourceURL string) error {
	if pct.IsNegative() || pct.GreaterThan(decimal.NewFromInt(100)) || sourceURL == "" {
		return errors.New("market: BI rate harus 0–100% dan punya link sumber")
	}
	return m.q.UpsertPolicyRate(ctx, store.UpsertPolicyRateParams{Key: key, EffectiveDate: effective, RatePct: pct, SourceUrl: sourceURL})
}

// PolicyRate mengembalikan suku bunga kebijakan yang berlaku pada tanggal asOf.
func (m *Market) PolicyRate(ctx context.Context, key string, asOf time.Time) (PolicyRate, error) {
	r, err := m.q.LatestPolicyRate(ctx, store.LatestPolicyRateParams{Key: key, EffectiveDate: asOf})
	if errors.Is(err, pgx.ErrNoRows) {
		return PolicyRate{}, ErrPolicyRateUnavailable
	}
	if err != nil {
		return PolicyRate{}, err
	}
	return PolicyRate{Pct: r.RatePct, EffectiveDate: r.EffectiveDate, SourceURL: r.SourceUrl}, nil
}
