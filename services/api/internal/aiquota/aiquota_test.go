package aiquota_test

import (
	"context"
	"errors"
	"math/rand/v2"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"kira/services/api/internal/aiquota"
	"kira/services/api/internal/platform"
)

// testQuota memakai bulan acak jauh di masa depan, supaya hitungan global (total harian,
// biaya bulanan) tidak tercampur data lain di database test.
func testQuota(t *testing.T, l aiquota.Limits) (*aiquota.Quota, time.Time) {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL tidak diisi")
	}
	db, err := platform.Connect(context.Background(), url)
	if err != nil {
		t.Fatal(err)
	}
	month := time.Date(2100+rand.IntN(800), time.Month(1+rand.IntN(12)), 1, 0, 0, 0, 0, time.UTC)
	// Hapus baris bulan ini (dan bulan berikutnya, dipakai TestBudgetCountsWholeMonth) setelah test,
	// supaya sisa data run sebelumnya tidak membuat bulan acak yang sama sudah "terpakai".
	t.Cleanup(func() {
		_, _ = db.Exec(context.Background(), "DELETE FROM aiquota.ai_usage_daily WHERE day >= $1 AND day < $2", month, month.AddDate(0, 2, 0))
		db.Close()
	})
	return aiquota.New(db, l), month
}

func TestTakePerClientAndTotalLimits(t *testing.T) {
	demo := uuid.New()
	q, day := testQuota(t, aiquota.Limits{Demo: demo, PerClientDaily: 2, TotalDaily: 3, MonthlyBudget: decimal.NewFromInt(5)})
	ctx, user := context.Background(), demo

	for i, want := range []int{1, 0} {
		left, err := q.Take(ctx, user, "a", day)
		if err != nil || left != want {
			t.Fatalf("take %d: left=%d err=%v, mau left=%d", i, left, err, want)
		}
	}
	if _, err := q.Take(ctx, user, "a", day); !errors.Is(err, aiquota.ErrDailyLimit) {
		t.Fatalf("client a pesan ke-3: err=%v, mau ErrDailyLimit", err)
	}
	if _, err := q.Take(ctx, user, "b", day); err != nil {
		t.Fatalf("client b pesan pertama: %v", err)
	}
	// Total hari ini sudah 3: client baru pun ditolak.
	if _, err := q.Take(ctx, user, "c", day); !errors.Is(err, aiquota.ErrDailyLimit) {
		t.Fatalf("total harian: err=%v, mau ErrDailyLimit", err)
	}
	// Hari berikutnya mulai dari nol.
	if _, err := q.Take(ctx, user, "a", day.AddDate(0, 0, 1)); err != nil {
		t.Fatalf("hari berikutnya: %v", err)
	}
}

func TestBudgetCountsWholeMonth(t *testing.T) {
	demo := uuid.New()
	q, month := testQuota(t, aiquota.Limits{Demo: demo, PerClientDaily: 100, TotalDaily: 100, MonthlyBudget: decimal.RequireFromString("0.05")})
	ctx, user := context.Background(), demo

	if err := q.Record(ctx, user, "a", month, aiquota.Usage{TokensIn: 1000, TokensOut: 200, CostUSD: decimal.RequireFromString("0.03")}); err != nil {
		t.Fatal(err)
	}
	if _, err := q.Take(ctx, user, "b", month.AddDate(0, 0, 9)); err != nil {
		t.Fatalf("masih di bawah budget: %v", err)
	}
	if err := q.Record(ctx, user, "b", month.AddDate(0, 0, 9), aiquota.Usage{CostUSD: decimal.RequireFromString("0.02")}); err != nil {
		t.Fatal(err)
	}
	if _, err := q.Take(ctx, user, "c", month.AddDate(0, 0, 20)); !errors.Is(err, aiquota.ErrBudgetExhausted) {
		t.Fatalf("budget 0.05 terpakai: err=%v, mau ErrBudgetExhausted", err)
	}
	// Bulan berikutnya budget mulai lagi.
	if _, err := q.Take(ctx, user, "c", month.AddDate(0, 1, 0)); err != nil {
		t.Fatalf("bulan berikutnya: %v", err)
	}
}

func TestRecordRejectsNegative(t *testing.T) {
	q, day := testQuota(t, aiquota.Limits{PerClientDaily: 1, TotalDaily: 1, MonthlyBudget: decimal.NewFromInt(1)})
	err := q.Record(context.Background(), uuid.New(), "a", day, aiquota.Usage{TokensIn: -1})
	if !errors.Is(err, aiquota.ErrInvalidUsage) {
		t.Fatalf("err=%v, mau ErrInvalidUsage", err)
	}
}

func TestRecordQualitySignals(t *testing.T) {
	demo := uuid.New()
	q, day := testQuota(t, aiquota.Limits{Demo: demo, PerClientDaily: 5, TotalDaily: 5, MonthlyBudget: decimal.NewFromInt(1)})
	ctx, user := context.Background(), demo

	for _, c := range []struct {
		client  string
		flagged bool
		ms      int
	}{{"a", false, 2000}, {"a", true, 6000}, {"b", false, 1000}} {
		if _, err := q.Take(ctx, user, c.client, day); err != nil {
			t.Fatal(err)
		}
		if err := q.Record(ctx, user, c.client, day, aiquota.Usage{CostUSD: decimal.RequireFromString("0.001"), Flagged: c.flagged, LatencyMS: c.ms}); err != nil {
			t.Fatal(err)
		}
	}
	// Satu pesan lagi yang gagal sebelum menjawab: dihitung di messages, tidak di answers.
	if _, err := q.Take(ctx, user, "b", day); err != nil {
		t.Fatal(err)
	}

	st, err := q.DayStats(ctx, day)
	if err != nil {
		t.Fatal(err)
	}
	if st.Messages != 4 || st.Answers != 3 || st.Flagged != 1 || st.AvgLatencyMS != 3000 || st.MaxLatencyMS != 6000 || !st.CostUSD.Equal(decimal.RequireFromString("0.003")) {
		t.Fatalf("stats = %+v", st)
	}
	if err := q.Record(ctx, user, "a", day, aiquota.Usage{LatencyMS: 700_000}); !errors.Is(err, aiquota.ErrInvalidUsage) {
		t.Fatalf("latensi 700 s: err=%v, mau ErrInvalidUsage", err)
	}
}

func TestBetaUserLimitsAcrossClients(t *testing.T) {
	q, day := testQuota(t, aiquota.Limits{
		Demo: uuid.New(), PerClientDaily: 100, PerUserDaily: 2, UserMonthlyBudget: decimal.RequireFromString("0.05"),
		TotalDaily: 100, MonthlyBudget: decimal.NewFromInt(5),
	})
	ctx, user, other := context.Background(), uuid.New(), uuid.New()

	// Batas harian per user dijumlah lintas perangkat/jaringan: ganti client tidak memberi kuota baru.
	for i, c := range []string{"wifi", "seluler"} {
		left, err := q.Take(ctx, user, c, day)
		if err != nil || left != 1-i {
			t.Fatalf("pesan %d lewat %s: left=%d err=%v, mau %d", i+1, c, left, err, 1-i)
		}
	}
	if _, err := q.Take(ctx, user, "kantor", day); !errors.Is(err, aiquota.ErrDailyLimit) {
		t.Fatalf("pesan ke-3 dari client baru: err=%v, mau ErrDailyLimit", err)
	}
	// User lain tidak terpengaruh.
	if _, err := q.Take(ctx, other, "wifi", day); err != nil {
		t.Fatalf("user lain: %v", err)
	}

	// Jatah biaya bulanan per user: habis untuk user ini, user lain tetap bisa (budget global masih ada).
	if err := q.Record(ctx, user, "wifi", day, aiquota.Usage{CostUSD: decimal.RequireFromString("0.05")}); err != nil {
		t.Fatal(err)
	}
	if _, err := q.Take(ctx, user, "wifi", day.AddDate(0, 0, 1)); !errors.Is(err, aiquota.ErrUserBudgetExhausted) {
		t.Fatalf("jatah bulanan habis: err=%v, mau ErrUserBudgetExhausted", err)
	}
	if _, err := q.Take(ctx, other, "wifi", day.AddDate(0, 0, 1)); err != nil {
		t.Fatalf("user lain setelah user pertama habis jatah: %v", err)
	}

	// Hash IP tidak disimpan untuk user beta: semua pemakaiannya di satu baris per hari.
	db, err := platform.Connect(ctx, os.Getenv("TEST_DATABASE_URL"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var clients []string
	rows, err := db.Query(ctx, `SELECT DISTINCT client FROM aiquota.ai_usage_daily WHERE user_id = $1`, user)
	if err != nil {
		t.Fatal(err)
	}
	for rows.Next() {
		var c string
		if err := rows.Scan(&c); err != nil {
			t.Fatal(err)
		}
		clients = append(clients, c)
	}
	if len(clients) != 1 || clients[0] != "" {
		t.Fatalf("client tersimpan untuk user beta: %q, mau hanya \"\"", clients)
	}
}
