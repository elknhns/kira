package ledger_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"kira/services/api/internal/ledger"
)

func spend(f fixture, env uuid.UUID, amount, key string, date time.Time) ledger.NewEntry {
	return ledger.NewEntry{Date: date, Description: "Makan", Envelope: env, IdempotencyKey: key, Postings: []ledger.Posting{
		{AccountID: f.food, Amount: d(amount)}, {AccountID: f.ewallet, Amount: d(amount).Neg()},
	}}
}

func TestReverseRestoresBalancesAndEnvelope(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	if _, err := f.l.Post(ctx, f.user, salary(f, "1000000", "")); err != nil {
		t.Fatal(err)
	}
	makan, err := f.l.CreateEnvelope(ctx, f.user, "Makan", ledger.EnvelopeSpending, 1)
	if err != nil {
		t.Fatal(err)
	}
	un, _ := f.l.UnassignedEnvelope(ctx, f.user)
	if err := f.l.Move(ctx, f.user, un, makan, d("300000"), day, ""); err != nil {
		t.Fatal(err)
	}
	if _, err := f.l.Post(ctx, f.user, ledger.NewEntry{Date: day, Description: "Isi e-wallet", Postings: []ledger.Posting{
		{AccountID: f.ewallet, Amount: d("500000")}, {AccountID: f.bank, Amount: d("-500000")},
	}}); err != nil {
		t.Fatal(err)
	}
	wrong, err := f.l.Post(ctx, f.user, spend(f, makan, "120000", "", day))
	if err != nil {
		t.Fatal(err)
	}

	rev, err := f.l.Reverse(ctx, f.user, wrong, day, "koreksi-1")
	if err != nil {
		t.Fatal(err)
	}
	if got := f.balance(t, f.ewallet); !got.Equal(d("500000")) {
		t.Errorf("saldo e-wallet = %s, mau 500000", got)
	}
	if got := f.envelope(t, ledger.EnvelopeSpending, makan); !got.Equal(d("300000")) {
		t.Errorf("amplop Makan = %s, mau kembali ke 300000", got)
	}
	if again, err := f.l.Reverse(ctx, f.user, wrong, day, "koreksi-1"); err != nil || again != rev {
		t.Errorf("key sama harus idempoten: %v %v", again, err)
	}
	if _, err := f.l.Reverse(ctx, f.user, wrong, day, "koreksi-2"); !errors.Is(err, ledger.ErrAlreadyReversed) {
		t.Errorf("membalik dua kali: err = %v", err)
	}
	if _, err := f.l.Reverse(ctx, f.user, rev, day, ""); !errors.Is(err, ledger.ErrInvalidEntry) {
		t.Errorf("membalik jurnal balik: err = %v", err)
	}
	if _, err := f.l.Reverse(ctx, uuid.New(), wrong, day, ""); !errors.Is(err, ledger.ErrNotFound) {
		t.Errorf("user lain: err = %v", err)
	}

	page, err := f.l.Entries(ctx, f.user, ledger.EntryFilter{AccountID: f.ewallet})
	if err != nil {
		t.Fatal(err)
	}
	flags := map[uuid.UUID]ledger.Entry{}
	for _, e := range page.Entries {
		flags[e.ID] = e
	}
	if e := flags[wrong]; e.ReversedBy.UUID != rev {
		t.Errorf("jurnal asli harus menunjuk jurnal baliknya: %+v", e.ReversedBy)
	}
	if e := flags[rev]; e.ReversesID.UUID != wrong || e.Kind != ledger.KindReversal || len(e.Postings) != 2 {
		t.Errorf("jurnal balik tidak lengkap: %+v", e)
	}
}

func TestEntriesPaginatesWithoutGapsOrDuplicates(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	if _, err := f.l.Post(ctx, f.user, salary(f, "1000000", "")); err != nil {
		t.Fatal(err)
	}
	for i := range 7 {
		e := spend(f, uuid.Nil, "1000", "", day.AddDate(0, 0, i%3)) // beberapa jurnal di tanggal yang sama
		e.Postings[1].AccountID = f.bank
		if _, err := f.l.Post(ctx, f.user, e); err != nil {
			t.Fatal(err)
		}
	}
	seen := map[uuid.UUID]bool{}
	var last time.Time
	cursor, pages := "", 0
	for {
		page, err := f.l.Entries(ctx, f.user, ledger.EntryFilter{AccountID: f.food, Cursor: cursor, Limit: 3})
		if err != nil {
			t.Fatal(err)
		}
		pages++
		for _, e := range page.Entries {
			if seen[e.ID] {
				t.Fatalf("jurnal %s muncul dua kali", e.ID)
			}
			if !last.IsZero() && e.Date.After(last) {
				t.Fatalf("urutan bukan terbaru dulu: %s setelah %s", e.Date, last)
			}
			seen[e.ID], last = true, e.Date
		}
		if page.NextCursor == "" {
			break
		}
		cursor = page.NextCursor
	}
	if len(seen) != 7 || pages != 3 {
		t.Errorf("dapat %d jurnal dalam %d halaman, mau 7 dalam 3 (gaji tidak menyentuh akun Makan)", len(seen), pages)
	}
	if _, err := f.l.Entries(ctx, f.user, ledger.EntryFilter{Cursor: "bukan-cursor"}); !errors.Is(err, ledger.ErrInvalidEntry) {
		t.Errorf("cursor rusak: err = %v", err)
	}
}

func TestBalancesAtAndFlows(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	nov, dec := day, day.AddDate(0, 1, 0)
	if _, err := f.l.Post(ctx, f.user, salary(f, "1000000", "")); err != nil {
		t.Fatal(err)
	}
	e := spend(f, uuid.Nil, "200000", "", dec)
	e.Postings[1].AccountID = f.bank
	id, err := f.l.Post(ctx, f.user, e)
	if err != nil {
		t.Fatal(err)
	}
	e2 := spend(f, uuid.Nil, "50000", "", dec)
	e2.Postings[1].AccountID = f.bank
	wrong, err := f.l.Post(ctx, f.user, e2)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.l.Reverse(ctx, f.user, wrong, dec, ""); err != nil {
		t.Fatal(err)
	}
	_ = id

	bals, err := f.l.BalancesAt(ctx, f.user, []time.Time{nov.AddDate(0, 0, -1), nov, dec})
	if err != nil {
		t.Fatal(err)
	}
	bankAt := func(at time.Time) string {
		for _, b := range bals[at] {
			if b.AccountID == f.bank {
				return b.Balance.String()
			}
		}
		return "?"
	}
	if got := bankAt(nov.AddDate(0, 0, -1)); got != "0" {
		t.Errorf("saldo sebelum gaji = %s", got)
	}
	if got := bankAt(nov); got != "1000000" {
		t.Errorf("saldo setelah gaji = %s", got)
	}
	if got := bankAt(dec); got != "800000" {
		t.Errorf("saldo Desember = %s", got)
	}

	flows, err := f.l.Flows(ctx, f.user, dec.AddDate(0, 0, -dec.Day()+1), dec.AddDate(0, 1, 0))
	if err != nil {
		t.Fatal(err)
	}
	if len(flows) != 1 || flows[0].AccountID != f.food || !flows[0].Amount.Equal(d("200000")) {
		t.Errorf("arus Desember = %+v, mau Makan 200000 (koreksi saling hapus, gaji di November)", flows)
	}
}
