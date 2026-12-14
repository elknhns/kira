package market_test

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"kira/services/api/internal/market"
	"kira/services/api/internal/platform"
)

func testMarket(t *testing.T) *market.Market {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL tidak diisi")
	}
	db, err := platform.Connect(context.Background(), url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(db.Close)
	return market.New(db)
}

func TestNewsUpsertAndInterleave(t *testing.T) {
	m := testMarket(t)
	ctx := context.Background()
	run := uuid.NewString()[:8]
	a, b := "A-"+run, "B-"+run
	now := time.Now().UTC().Truncate(time.Second)
	item := func(src, slug string, ago time.Duration) market.NewsItem {
		return market.NewsItem{Source: src, URL: "https://example.com/" + run + "/" + slug, Title: slug, PublishedAt: now.Add(-ago), Tags: []string{}}
	}
	// Sumber A punya dua berita terbaru; B satu berita yang lebih lama.
	if err := m.PutNews(ctx, []market.NewsItem{item(a, "a1", time.Minute), item(a, "a2", 2*time.Minute), item(b, "b1", time.Hour)}); err != nil {
		t.Fatal(err)
	}
	// Upsert: URL yang sama memperbarui judul, bukan menambah baris.
	upd := item(a, "a1", time.Minute)
	upd.Title, upd.Snippet = "a1 (diperbarui)", "cuplikan"
	if err := m.PutNews(ctx, []market.NewsItem{upd}); err != nil {
		t.Fatal(err)
	}

	items, err := m.News(ctx, 30)
	if err != nil {
		t.Fatal(err)
	}
	pos := map[string]int{}
	for i, it := range items {
		if it.Source == a || it.Source == b {
			if _, dup := pos[it.Title]; dup {
				t.Fatalf("berita ganda: %q", it.Title)
			}
			pos[it.Title] = i
		}
	}
	if len(pos) != 3 {
		t.Fatalf("berita run ini = %v", pos)
	}
	if _, ok := pos["a1 (diperbarui)"]; !ok {
		t.Fatalf("upsert tidak memperbarui judul: %v", pos)
	}
	// Berselang-seling: berita terbaru B (rank 1) muncul sebelum berita kedua A (rank 2).
	if pos["b1"] > pos["a2"] {
		t.Errorf("b1 di posisi %d setelah a2 di %d", pos["b1"], pos["a2"])
	}
}

func TestPolicyRateEffectiveOnDate(t *testing.T) {
	m := testMarket(t)
	ctx := context.Background()
	key := "TEST_" + uuid.NewString()[:8]
	d := func(s string) time.Time { v, _ := time.Parse(time.DateOnly, s); return v }
	for _, r := range []struct{ date, pct string }{{"2026-07-22", "5.75"}, {"2026-11-18", "6.00"}} {
		if err := m.PutPolicyRate(ctx, key, d(r.date), decimal.RequireFromString(r.pct), "https://www.bi.go.id/"); err != nil {
			t.Fatal(err)
		}
	}
	got, err := m.PolicyRate(ctx, key, d("2026-11-17"))
	if err != nil || got.Pct.String() != "5.75" {
		t.Errorf("sehari sebelum RDG: %+v, %v", got, err)
	}
	got, err = m.PolicyRate(ctx, key, d("2026-12-14"))
	if err != nil || got.Pct.String() != "6" || !got.EffectiveDate.Equal(d("2026-11-18")) {
		t.Errorf("hari ini: %+v, %v", got, err)
	}
	if _, err := m.PolicyRate(ctx, key, d("2026-01-01")); err != market.ErrPolicyRateUnavailable {
		t.Errorf("sebelum data pertama: err = %v", err)
	}
	if err := m.PutPolicyRate(ctx, key, d("2026-12-17"), decimal.RequireFromString("6.25"), ""); err == nil {
		t.Error("tanpa link sumber harus ditolak")
	}
}
