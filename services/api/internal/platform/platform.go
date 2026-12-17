// Package platform berisi infrastruktur bersama yang sengaja dangkal:
// konfigurasi, koneksi database, dan helper transaksi. Tidak ada aturan domain di sini.
package platform

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strconv"

	"github.com/google/uuid"
	pgxdecimal "github.com/jackc/pgx-shopspring-decimal"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shopspring/decimal"
)

// Config dibaca dari environment variable (lihat .env.example di root repo).
type Config struct {
	DatabaseURL string
	Addr        string
	// DemoUserID adalah user persona Raka: sub token untuk pengunjung tanpa sesi.
	// Hanya-baca; nilainya harus sama dengan DEMO_USER_ID di web.
	DemoUserID uuid.UUID
	// JobsSecret melindungi /internal/jobs/* (dipanggil penjadwal). Kosong = endpoint mati.
	JobsSecret string
	// Batas asisten AI (aiquota). Budget di bawah batas keras AI Gateway (US$10/bulan).
	AIPerClientDaily    int             // AI_DAILY_MESSAGES_PER_CLIENT, default 20 (demo, per hash IP)
	AIPerUserDaily      int             // AI_DAILY_MESSAGES_PER_USER, default 30 (user beta)
	AIUserMonthlyBudget decimal.Decimal // AI_MONTHLY_BUDGET_PER_USER_USD, default 1 (user beta)
	AITotalDaily        int             // AI_DAILY_MESSAGES_TOTAL, default 500
	AIMonthlyBudget     decimal.Decimal // AI_MONTHLY_BUDGET_USD, default 8
	// Sentry (error monitoring). Kosong = mati. Diisi integrasi Sentry di Vercel Marketplace.
	SentryDSN     string // SENTRY_DSN, atau NEXT_PUBLIC_SENTRY_DSN (integrasi Vercel hanya mengisi yang ini)
	SentryEnv     string // VERCEL_ENV (production/preview), default "development"
	SentryRelease string // VERCEL_GIT_COMMIT_SHA
}

func LoadConfig() (Config, error) {
	cfg := Config{
		DatabaseURL: os.Getenv("DATABASE_URL"), Addr: os.Getenv("ADDR"), JobsSecret: os.Getenv("JOBS_SECRET"),
		SentryDSN: firstEnv("SENTRY_DSN", "NEXT_PUBLIC_SENTRY_DSN"), SentryEnv: os.Getenv("VERCEL_ENV"), SentryRelease: os.Getenv("VERCEL_GIT_COMMIT_SHA"),
	}
	if cfg.SentryEnv == "" {
		cfg.SentryEnv = "development"
	}
	if cfg.DatabaseURL == "" {
		return cfg, errors.New("DATABASE_URL wajib diisi")
	}
	if cfg.Addr == "" && os.Getenv("PORT") != "" {
		cfg.Addr = ":" + os.Getenv("PORT") // Vercel memberi port lewat PORT
	}
	if cfg.Addr == "" {
		cfg.Addr = ":8080"
	}
	id, err := uuid.Parse(os.Getenv("DEMO_USER_ID"))
	if err != nil {
		return cfg, fmt.Errorf("DEMO_USER_ID tidak valid: %w", err)
	}
	cfg.DemoUserID = id
	if cfg.AIPerClientDaily, err = envInt("AI_DAILY_MESSAGES_PER_CLIENT", 20); err != nil {
		return cfg, err
	}
	if cfg.AITotalDaily, err = envInt("AI_DAILY_MESSAGES_TOTAL", 500); err != nil {
		return cfg, err
	}
	if cfg.AIPerUserDaily, err = envInt("AI_DAILY_MESSAGES_PER_USER", 30); err != nil {
		return cfg, err
	}
	if cfg.AIMonthlyBudget, err = envDecimal("AI_MONTHLY_BUDGET_USD", 8); err != nil {
		return cfg, err
	}
	if cfg.AIUserMonthlyBudget, err = envDecimal("AI_MONTHLY_BUDGET_PER_USER_USD", 1); err != nil {
		return cfg, err
	}
	return cfg, nil
}

func envDecimal(name string, def int64) (decimal.Decimal, error) {
	v := os.Getenv(name)
	if v == "" {
		return decimal.NewFromInt(def), nil
	}
	d, err := decimal.NewFromString(v)
	if err != nil {
		return d, fmt.Errorf("%s tidak valid: %w", name, err)
	}
	return d, nil
}

// Connect membuka pool pgx kecil (cocok untuk serverless + endpoint pooled Neon)
// dan mendaftarkan codec numeric ↔ decimal.Decimal.
func Connect(ctx context.Context, url string) (*pgxpool.Pool, error) {
	pc, err := pgxpool.ParseConfig(url)
	if err != nil {
		return nil, err
	}
	pc.MaxConns = 4
	pc.AfterConnect = func(_ context.Context, c *pgx.Conn) error {
		pgxdecimal.Register(c.TypeMap())
		return nil
	}
	return pgxpool.NewWithConfig(ctx, pc)
}

// InTx menjalankan fn dalam satu transaksi. Commit kalau fn sukses, rollback kalau gagal.
// Constraint trigger yang DEFERRED (invarian ledger) dicek saat commit, jadi errornya
// bisa muncul dari sini.
func InTx(ctx context.Context, db *pgxpool.Pool, fn func(pgx.Tx) error) error {
	tx, err := db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx) //nolint:errcheck // no-op setelah commit
	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func envInt(name string, def int) (int, error) {
	v := os.Getenv(name)
	if v == "" {
		return def, nil
	}
	n, err := strconv.Atoi(v)
	if err != nil || n < 0 {
		return 0, fmt.Errorf("%s harus bilangan bulat ≥ 0", name)
	}
	return n, nil
}

// firstEnv mengembalikan nilai env pertama yang tidak kosong.
func firstEnv(keys ...string) string {
	for _, k := range keys {
		if v := os.Getenv(k); v != "" {
			return v
		}
	}
	return ""
}
