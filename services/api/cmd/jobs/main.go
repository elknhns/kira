// Command jobs menjalankan job data pasar langsung ke DATABASE_URL, tanpa lewat HTTP:
// berguna di lokal dan untuk mengisi database baru.
//
//	task jobs:run -- fx news
package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"

	"kira/services/api/internal/market"
	"kira/services/api/internal/platform"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		slog.Error("job gagal", "err", err)
		os.Exit(1)
	}
}

func run(jobs []string) error {
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		return fmt.Errorf("DATABASE_URL wajib diisi")
	}
	if len(jobs) == 0 {
		jobs = []string{"fx", "news"}
	}
	ctx := context.Background()
	db, err := platform.Connect(ctx, url)
	if err != nil {
		return err
	}
	defer db.Close()
	m := market.New(db)
	for _, job := range jobs {
		switch job {
		case "fx":
			q, err := m.RefreshFX(ctx)
			if err != nil {
				return err
			}
			fmt.Printf("fx: USD/IDR %s (%s)\n", q.Rate, q.Date.Format("2006-01-02"))
		case "news":
			res := m.RefreshNews(ctx, market.Feeds)
			fmt.Printf("news: tersimpan %v, gagal %v\n", res.Saved, res.Errors)
		default:
			return fmt.Errorf("job %q tidak dikenal (fx, news)", job)
		}
	}
	return nil
}
