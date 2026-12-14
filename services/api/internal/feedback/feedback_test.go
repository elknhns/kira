package feedback_test

import (
	"context"
	"errors"
	"math/rand/v2"
	"os"
	"strings"
	"testing"
	"time"

	"kira/services/api/internal/feedback"
	"kira/services/api/internal/platform"
)

// testFeedback memakai hari acak jauh di masa depan, supaya batas total harian tidak tercampur
// data lain di database test.
func testFeedback(t *testing.T, l feedback.Limits) (*feedback.Feedback, time.Time) {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL tidak diisi")
	}
	db, err := platform.Connect(context.Background(), url)
	if err != nil {
		t.Fatal(err)
	}
	day := time.Date(2100+rand.IntN(800), time.Month(1+rand.IntN(12)), 1+rand.IntN(27), 0, 0, 0, 0, time.UTC)
	t.Cleanup(func() {
		_, _ = db.Exec(context.Background(), "DELETE FROM feedback.messages WHERE day >= $1 AND day < $2", day, day.AddDate(0, 0, 2))
		db.Close()
	})
	return feedback.New(db, l), day
}

func ok(client string) feedback.Entry {
	return feedback.Entry{Client: client, Page: "/id/simulate", Locale: "id", Sentiment: 1}
}

func TestSubmitLimits(t *testing.T) {
	f, day := testFeedback(t, feedback.Limits{PerClientDaily: 2, TotalDaily: 3})
	ctx := context.Background()

	for i := range 2 {
		if err := f.Submit(ctx, day, ok("a")); err != nil {
			t.Fatalf("client a ke-%d: %v", i+1, err)
		}
	}
	if err := f.Submit(ctx, day, ok("a")); !errors.Is(err, feedback.ErrDailyLimit) {
		t.Fatalf("client a ke-3: err=%v, mau ErrDailyLimit", err)
	}
	if err := f.Submit(ctx, day, ok("b")); err != nil {
		t.Fatalf("client b: %v", err)
	}
	// Total hari ini sudah 3: client baru pun ditolak.
	if err := f.Submit(ctx, day, ok("c")); !errors.Is(err, feedback.ErrDailyLimit) {
		t.Fatalf("total harian: err=%v, mau ErrDailyLimit", err)
	}
	if err := f.Submit(ctx, day.AddDate(0, 0, 1), ok("a")); err != nil {
		t.Fatalf("hari berikutnya: %v", err)
	}
}

func TestSubmitValidation(t *testing.T) {
	f, day := testFeedback(t, feedback.Limits{PerClientDaily: 100, TotalDaily: 100})
	ctx := context.Background()
	bad := map[string]func(*feedback.Entry){
		"page kosong":         func(e *feedback.Entry) { e.Page = "" },
		"page berisi query":   func(e *feedback.Entry) { e.Page = "/id/simulate?income=1" },
		"page bukan path":     func(e *feedback.Entry) { e.Page = "https://x.test/id" },
		"locale lain":         func(e *feedback.Entry) { e.Locale = "fr" },
		"sentiment 2":         func(e *feedback.Entry) { e.Sentiment = 2 },
		"pesan terlalu besar": func(e *feedback.Entry) { e.Message = strings.Repeat("é", feedback.MaxMessage+1) },
		"tanpa isi":           func(e *feedback.Entry) { e.Sentiment = 0; e.Message = "   " },
	}
	for name, mut := range bad {
		e := ok("v")
		mut(&e)
		if err := f.Submit(ctx, day, e); !errors.Is(err, feedback.ErrInvalid) {
			t.Errorf("%s: err=%v, mau ErrInvalid", name, err)
		}
	}
	// 1000 karakter multibyte masih boleh; penilaian 0 dengan pesan juga boleh.
	e := ok("v")
	e.Sentiment, e.Message = 0, "  "+strings.Repeat("é", feedback.MaxMessage)+"  "
	if err := f.Submit(ctx, day, e); err != nil {
		t.Fatalf("pesan 1000 karakter: %v", err)
	}
	got, err := f.Recent(ctx, 1)
	if err != nil || len(got) != 1 || got[0].Message != strings.Repeat("é", feedback.MaxMessage) {
		t.Fatalf("recent: %v %+v (pesan harus di-trim)", err, got)
	}
}
