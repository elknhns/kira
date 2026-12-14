// Package feedback menyimpan masukan pengunjung dari tombol feedback (sinyal validasi PoC).
//
// Kartu modul
//
//   - Submit(day, Entry): menyimpan satu feedback. ErrInvalid kalau isinya tidak valid
//     (halaman kosong, bahasa bukan id/en, penilaian di luar -1..1, pesan > 1000 karakter,
//     atau penilaian 0 tanpa pesan). ErrDailyLimit kalau client ini atau total hari itu sudah
//     mencapai batas (cek & simpan dalam satu statement).
//   - Recent(n): n feedback terbaru, untuk dibaca pemilik lewat `task feedback`.
//   - Tidak terikat user dan tidak menyimpan IP, email, atau nama. client = hash IP dari web,
//     hanya untuk batas harian (sama seperti aiquota).
//
// Test: task test:api -- ./internal/feedback/...
package feedback

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"kira/services/api/internal/feedback/store"
)

var (
	ErrInvalid    = errors.New("feedback: isi tidak valid")
	ErrDailyLimit = errors.New("feedback: batas feedback hari ini tercapai")
)

const MaxMessage = 1000

type Limits struct {
	PerClientDaily int
	TotalDaily     int
}

type Feedback struct {
	q      *store.Queries
	limits Limits
}

func New(db *pgxpool.Pool, l Limits) *Feedback { return &Feedback{q: store.New(db), limits: l} }

// Sentiment: -1 tidak membantu, 0 tanpa penilaian, 1 membantu.
type Entry struct {
	Client    string
	Page      string // path tanpa query, mis. /id/simulate
	Locale    string
	Sentiment int
	Message   string
}

type Saved struct {
	ID        int64
	CreatedAt time.Time
	Entry
}

func (e Entry) validate() error {
	switch {
	case len(e.Client) > 64:
		return fmt.Errorf("%w: client maksimal 64 karakter", ErrInvalid)
	case e.Page == "" || len(e.Page) > 200 || !strings.HasPrefix(e.Page, "/") || strings.ContainsAny(e.Page, "?#"):
		return fmt.Errorf("%w: page harus path tanpa query (1–200 karakter)", ErrInvalid)
	case e.Locale != "id" && e.Locale != "en":
		return fmt.Errorf("%w: locale harus id atau en", ErrInvalid)
	case e.Sentiment < -1 || e.Sentiment > 1:
		return fmt.Errorf("%w: sentiment harus -1, 0, atau 1", ErrInvalid)
	case !utf8.ValidString(e.Message) || utf8.RuneCountInString(e.Message) > MaxMessage:
		return fmt.Errorf("%w: pesan maksimal %d karakter", ErrInvalid, MaxMessage)
	case e.Sentiment == 0 && strings.TrimSpace(e.Message) == "":
		return fmt.Errorf("%w: isi penilaian atau pesan", ErrInvalid)
	}
	return nil
}

// Submit menyimpan satu feedback bila masih di bawah batas harian.
func (f *Feedback) Submit(ctx context.Context, day time.Time, e Entry) error {
	e.Message = strings.TrimSpace(e.Message)
	if err := e.validate(); err != nil {
		return err
	}
	_, err := f.q.Submit(ctx, store.SubmitParams{
		Day: day, Client: e.Client, Page: e.Page, Locale: e.Locale, Sentiment: int16(e.Sentiment), Message: e.Message,
		MaxPerClient: int32(f.limits.PerClientDaily), MaxTotal: int32(f.limits.TotalDaily),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrDailyLimit
	}
	return err
}

// Recent mengembalikan n feedback terbaru (tanpa client).
func (f *Feedback) Recent(ctx context.Context, n int) ([]Saved, error) {
	rows, err := f.q.Recent(ctx, int32(n))
	if err != nil {
		return nil, err
	}
	out := make([]Saved, len(rows))
	for i, r := range rows {
		out[i] = Saved{ID: r.ID, CreatedAt: r.CreatedAt, Entry: Entry{Page: r.Page, Locale: r.Locale, Sentiment: int(r.Sentiment), Message: r.Message}}
	}
	return out, nil
}
