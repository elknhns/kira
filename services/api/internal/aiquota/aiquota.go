// Package aiquota menjaga biaya asisten AI: batas pesan dan budget bulanan.
//
// Kartu modul
//
//   - Take(user, client, day): sebelum memanggil LLM. Menolak dengan ErrBudgetExhausted kalau
//     biaya bulan berjalan ≥ budget, atau ErrDailyLimit kalau pesan client hari ini atau total
//     pesan hari ini sudah mencapai batas. Kalau lolos, satu pesan langsung tercatat.
//   - Record(user, client, day, usage): setelah LLM menjawab: token, biaya, flag pemeriksa
//     angka, dan latensi ditambahkan (sinyal kualitas & performa di production).
//   - DayStats(day): ringkasan semua client sehari: jawaban, persen jawaban ber-flag, biaya,
//     latensi rata-rata & maksimum.
//   - client = hash IP pengunjung yang dibuat web (bukan IP mentah); satu user demo dipakai
//     banyak pengunjung, jadi batas harian dihitung per client.
//   - Isi percakapan tidak pernah disimpan di sini (TD §14).
//   - Budget di sini sengaja di bawah batas keras AI Gateway, supaya pengunjung melihat pesan
//     ramah "kuota habis", bukan error dari Gateway.
//
// Test: task test:api -- ./internal/aiquota/...
package aiquota

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shopspring/decimal"

	"kira/services/api/internal/aiquota/store"
)

var (
	ErrDailyLimit      = errors.New("aiquota: batas pesan harian tercapai")
	ErrBudgetExhausted = errors.New("aiquota: budget AI bulan ini habis")
	ErrInvalidUsage    = errors.New("aiquota: token, biaya, atau latensi negatif")
)

type Limits struct {
	PerClientDaily int             // pesan per client per hari
	TotalDaily     int             // pesan semua client per hari
	MonthlyBudget  decimal.Decimal // USD per bulan kalender
}

type Quota struct {
	q      *store.Queries
	limits Limits
}

func New(db *pgxpool.Pool, l Limits) *Quota { return &Quota{q: store.New(db), limits: l} }

// Usage satu jawaban LLM.
type Usage struct {
	TokensIn, TokensOut int
	CostUSD             decimal.Decimal
	// Flagged: jawaban memuat angka yang tidak cocok dengan data tool.
	Flagged bool
	// LatencyMS: dari request masuk sampai jawaban selesai.
	LatencyMS int
}

// Take mencatat satu pesan bila masih di bawah semua batas. Mengembalikan sisa pesan client hari ini.
func (a *Quota) Take(ctx context.Context, user uuid.UUID, client string, day time.Time) (int, error) {
	monthStart := time.Date(day.Year(), day.Month(), 1, 0, 0, 0, 0, time.UTC)
	cost, err := a.q.CostSince(ctx, monthStart)
	if err != nil {
		return 0, err
	}
	if cost.GreaterThanOrEqual(a.limits.MonthlyBudget) {
		return 0, ErrBudgetExhausted
	}
	total, err := a.q.MessagesOnDay(ctx, day)
	if err != nil {
		return 0, err
	}
	if int(total) >= a.limits.TotalDaily {
		return 0, ErrDailyLimit
	}
	n, err := a.q.TakeMessage(ctx, store.TakeMessageParams{UserID: user, Day: day, Client: client, MaxMessages: int32(a.limits.PerClientDaily)})
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, ErrDailyLimit
	}
	if err != nil {
		return 0, err
	}
	return a.limits.PerClientDaily - int(n), nil
}

// Record menambahkan token & biaya satu jawaban ke baris client hari itu.
func (a *Quota) Record(ctx context.Context, user uuid.UUID, client string, day time.Time, u Usage) error {
	if u.TokensIn < 0 || u.TokensOut < 0 || u.CostUSD.IsNegative() || u.LatencyMS < 0 || u.LatencyMS > maxLatencyMS {
		return ErrInvalidUsage
	}
	return a.q.AddUsage(ctx, store.AddUsageParams{
		UserID: user, Day: day, Client: client,
		TokensIn: int32(u.TokensIn), TokensOut: int32(u.TokensOut), CostUsd: u.CostUSD,
		Flagged: flag(u.Flagged), LatencyMs: int32(u.LatencyMS),
	})
}

func flag(b bool) int32 {
	if b {
		return 1
	}
	return 0
}

// maxLatencyMS membatasi latensi yang diterima (10 menit), di atas itu pasti data rusak.
const maxLatencyMS = 600_000

// Stats ringkasan satu hari untuk semua client.
type Stats struct {
	Messages, Answers, Flagged int
	CostUSD                    decimal.Decimal
	AvgLatencyMS, MaxLatencyMS int
}

// DayStats meringkas pemakaian semua client pada satu hari.
func (a *Quota) DayStats(ctx context.Context, day time.Time) (Stats, error) {
	r, err := a.q.DayStats(ctx, day)
	if err != nil {
		return Stats{}, err
	}
	st := Stats{Messages: int(r.Messages), Answers: int(r.Answers), Flagged: int(r.Flagged), CostUSD: r.CostUsd, MaxLatencyMS: int(r.LatencyMsMax)}
	if r.Answers > 0 {
		st.AvgLatencyMS = int(r.LatencyMsSum / int64(r.Answers))
	}
	return st, nil
}
