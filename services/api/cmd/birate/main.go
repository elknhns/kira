// Command birate menyimpan BI-Rate setelah Rapat Dewan Gubernur BI (diisi manual, bukan scraping).
//
//	task bi-rate:set -- -pct 6.00 -date 2026-11-18 -url https://www.bi.go.id/...
//
// Tanggal = tanggal siaran pers RDG. Menjalankan ulang dengan tanggal yang sama menimpa nilainya.
package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/shopspring/decimal"

	"kira/services/api/internal/market"
	"kira/services/api/internal/platform"
)

func main() {
	pct := flag.String("pct", "", "BI-Rate dalam persen, mis. 6.00")
	date := flag.String("date", "", "tanggal siaran pers RDG, YYYY-MM-DD")
	link := flag.String("url", "", "link siaran pers di bi.go.id")
	flag.Parse()
	if err := run(*pct, *date, *link); err != nil {
		slog.Error("bi-rate gagal", "err", err)
		os.Exit(1)
	}
}

func run(pct, date, link string) error {
	p, err := decimal.NewFromString(pct)
	if err != nil {
		return fmt.Errorf("-pct tidak valid: %w", err)
	}
	d, err := time.Parse(time.DateOnly, date)
	if err != nil {
		return fmt.Errorf("-date tidak valid: %w", err)
	}
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		return fmt.Errorf("DATABASE_URL wajib diisi")
	}
	ctx := context.Background()
	db, err := platform.Connect(ctx, url)
	if err != nil {
		return err
	}
	defer db.Close()
	if err := market.New(db).PutPolicyRate(ctx, market.BIRate, d, p, link); err != nil {
		return err
	}
	fmt.Printf("BI-Rate %s%% berlaku %s tersimpan.\n", p.StringFixed(2), date)
	return nil
}
