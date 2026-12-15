// Command invite membuat kode undangan beta tertutup (auth.invite, sekali pakai) atau
// menampilkan statusnya. Kode dipakai saat daftar di /login (email maupun Google).
//
//	task invite -- -note "teman kantor"          # 1 kode, berlaku 30 hari
//	task invite -- -n 5 -days 14 -note "batch 1"
//	task invite -- -list
package main

import (
	"context"
	"crypto/rand"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"regexp"
	"text/tabwriter"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"kira/services/api/internal/platform"
)

func main() {
	n := flag.Int("n", 1, "jumlah kode")
	days := flag.Int("days", 30, "masa berlaku (hari); 0 = tanpa batas")
	note := flag.String("note", "", "untuk siapa (tanpa data pribadi, mis. \"batch 1\")")
	list := flag.Bool("list", false, "tampilkan kode yang ada")
	flag.Parse()
	if err := run(*n, *days, *note, *list); err != nil {
		slog.Error("invite gagal", "err", err)
		os.Exit(1)
	}
}

// Sama dengan CHECK di 00005_auth.sql dan normalizeInvite di web.
var codeShape = regexp.MustCompile(`^[A-Z0-9-]{6,32}$`)

// Alfabet Crockford base32: tanpa I, L, O, U, jadi tidak ada yang tertukar dengan 1/0 saat
// diketik ulang dari chat (web memetakan O→0 dan I/L→1, lihat normalizeInvite).
const alphabet = "0123456789ABCDEFGHJKMNPQRSTVWXYZ"

// newCode membuat kode seperti KIRA-7Q4M-X2PD: 8 simbol acak × 5 bit = 40 bit (~10¹² kemungkinan).
// Cukup untuk 30 kode tanpa batas percobaan: menebak satu kode butuh ~3×10¹⁰ request.
// Awalan KIRA- hanya penanda, tidak menambah keacakan.
func newCode() (string, error) {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	for i := range b {
		b[i] = alphabet[b[i]%32] // 256 habis dibagi 32: tidak bias
	}
	return fmt.Sprintf("KIRA-%s-%s", b[:4], b[4:]), nil
}

func run(n, days int, note string, list bool) error {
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
	if list {
		return show(ctx, db)
	}

	var expires *time.Time
	if days > 0 {
		t := time.Now().AddDate(0, 0, days)
		expires = &t
	}
	for range n {
		code, err := newCode()
		if err != nil {
			return err
		}
		if !codeShape.MatchString(code) {
			return fmt.Errorf("kode %q tidak cocok dengan format %s", code, codeShape)
		}
		if _, err := db.Exec(ctx, `INSERT INTO auth.invite (code, note, expires_at) VALUES ($1, $2, $3)`, code, note, expires); err != nil {
			return err
		}
		fmt.Println(code)
	}
	return nil
}

func show(ctx context.Context, db *pgxpool.Pool) error {
	rows, err := db.Query(ctx, `SELECT code, note, created_at, expires_at, used_at FROM auth.invite ORDER BY created_at DESC`)
	if err != nil {
		return err
	}
	defer rows.Close()
	tw := tabwriter.NewWriter(os.Stdout, 0, 2, 2, ' ', 0)
	fmt.Fprintln(tw, "KODE\tCATATAN\tDIBUAT\tSTATUS")
	for rows.Next() {
		var code, note string
		var created time.Time
		var expires, used *time.Time
		if err := rows.Scan(&code, &note, &created, &expires, &used); err != nil {
			return err
		}
		status := "aktif"
		switch {
		case used != nil:
			status = "dipakai " + used.Format("2006-01-02")
		case expires != nil && expires.Before(time.Now()):
			status = "kedaluwarsa"
		}
		fmt.Fprintf(tw, "%s\t%s\t%s\t%s\n", code, note, created.Format("2006-01-02"), status)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	return tw.Flush()
}
