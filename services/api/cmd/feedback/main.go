// Command feedback mencetak feedback pengunjung terbaru (sinyal validasi PoC).
//
//	task feedback            # 30 terbaru dari DATABASE_URL
//	task feedback -- -n 100
package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"strings"
	"text/tabwriter"

	"kira/services/api/internal/feedback"
	"kira/services/api/internal/platform"
)

func main() {
	n := flag.Int("n", 30, "jumlah feedback terbaru")
	flag.Parse()
	if err := run(*n); err != nil {
		slog.Error("feedback gagal", "err", err)
		os.Exit(1)
	}
}

var face = map[int]string{-1: "👎", 0: "·", 1: "👍"}

func run(n int) error {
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
	rows, err := feedback.New(db, feedback.Limits{}).Recent(ctx, n)
	if err != nil {
		return err
	}
	if len(rows) == 0 {
		fmt.Println("Belum ada feedback.")
		return nil
	}
	tw := tabwriter.NewWriter(os.Stdout, 0, 2, 2, ' ', 0)
	fmt.Fprintln(tw, "WAKTU (UTC)\tHALAMAN\t\tPESAN")
	for _, r := range rows {
		msg := strings.Join(strings.Fields(r.Message), " ")
		fmt.Fprintf(tw, "%s\t%s\t%s\t%s\n", r.CreatedAt.UTC().Format("2006-01-02 15:04"), r.Page, face[r.Sentiment], msg)
	}
	return tw.Flush()
}
