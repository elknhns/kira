package market

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"
)

func TestParseECBAndCrossRate(t *testing.T) {
	b, err := os.ReadFile("testdata/ecb-daily.xml")
	if err != nil {
		t.Fatal(err)
	}
	r, err := ParseECB(b)
	if err != nil {
		t.Fatal(err)
	}
	if r.Date.Format(time.DateOnly) != "2026-12-11" || r.Rates["USD"].String() != "1.082" || r.Rates["IDR"].String() != "19898.95" {
		t.Fatalf("ecb = %s %v", r.Date, r.Rates)
	}
	usdIDR, err := r.Cross("USD", "IDR")
	if err != nil {
		t.Fatal(err)
	}
	// 19898.95 / 1.0820 = 18390.896488…
	if usdIDR.String() != "18390.896488" {
		t.Errorf("USD/IDR = %s", usdIDR)
	}
	if _, err := r.Cross("USD", "XYZ"); err == nil {
		t.Error("mata uang yang tidak ada harus error")
	}
	if _, err := ParseECB([]byte("<html>maintenance</html>")); err == nil {
		t.Error("HTML bukan XML ECB harus error")
	}
}

func TestParseRSSSanitizesAndFilters(t *testing.T) {
	b, err := os.ReadFile("testdata/sample-rss.xml")
	if err != nil {
		t.Fatal(err)
	}
	items, err := ParseRSS(b, "Contoh")
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 2 {
		t.Fatalf("items = %+v", items)
	}
	// Urut terbaru dulu.
	rupiah, bi := items[0], items[1]
	if rupiah.Title != "Rupiah menguat tipis" || rupiah.Snippet != "" || strings.Join(rupiah.Tags, ",") != "rupiah" {
		t.Errorf("rupiah = %+v", rupiah)
	}
	if bi.Snippet != "Bank Indonesia menaikkan suku bunga acuan & pasar menanti efeknya ke KPR." {
		t.Errorf("snippet = %q", bi.Snippet)
	}
	if strings.Join(bi.Tags, ",") != "bi_rate,kpr" || bi.Source != "Contoh" || !bi.PublishedAt.Equal(time.Date(2026, 11, 18, 7, 30, 0, 0, time.UTC)) {
		t.Errorf("bi = %+v", bi)
	}
}

func TestCleanTextTruncatesOnWordBoundary(t *testing.T) {
	long := strings.Repeat("kata ", 100)
	got := cleanText(long, 30)
	if !strings.HasSuffix(got, "…") || len([]rune(got)) > 31 || strings.Contains(got, "kat…") {
		t.Errorf("got %q", got)
	}
	if cleanText("<p>Halo&nbsp;dunia</p>", 0) != "Halo dunia" {
		t.Errorf("entitas: %q", cleanText("<p>Halo&nbsp;dunia</p>", 0))
	}
}

// TestLiveFeeds memeriksa feed sungguhan. Jalankan manual: KIRA_LIVE_FEEDS=1 go test ./internal/market -run Live -v
func TestLiveFeeds(t *testing.T) {
	if os.Getenv("KIRA_LIVE_FEEDS") == "" {
		t.Skip("set KIRA_LIVE_FEEDS=1 untuk memeriksa feed sungguhan")
	}
	for _, f := range Feeds {
		b, err := fetch(context.Background(), f.URL)
		if err != nil {
			t.Errorf("%s: %v", f.Source, err)
			continue
		}
		items, err := ParseRSS(b, f.Source)
		if err != nil || len(items) == 0 {
			t.Errorf("%s: %d item, err %v", f.Source, len(items), err)
			continue
		}
		t.Logf("%s: %d item, terbaru %s, cuplikan %d karakter", f.Source, len(items), items[0].PublishedAt, len([]rune(items[0].Snippet)))
	}
}
