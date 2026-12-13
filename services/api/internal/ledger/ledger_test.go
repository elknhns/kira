package ledger_test

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shopspring/decimal"

	"kira/services/api/internal/ledger"
	"kira/services/api/internal/platform"
)

// Test ini memakai Postgres sungguhan yang sudah dimigrasi (TEST_DATABASE_URL).
// Setiap test memakai user acak, jadi tidak perlu membersihkan tabel.
func testDB(t *testing.T) *pgxpool.Pool {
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
	return db
}

type pgxTx = pgx.Tx

var day = time.Date(2026, 11, 25, 0, 0, 0, 0, time.UTC)

func d(s string) decimal.Decimal { return decimal.RequireFromString(s) }

type fixture struct {
	l                           *ledger.Ledger
	user                        uuid.UUID
	bank, ewallet, salary, food uuid.UUID
	usd, fxIDR, fxUSD           uuid.UUID
}

func setup(t *testing.T) fixture {
	t.Helper()
	ctx := context.Background()
	f := fixture{l: ledger.New(testDB(t)), user: uuid.New()}
	mk := func(name string, typ ledger.AccountType, sub, cur string, onBudget bool) uuid.UUID {
		id, err := f.l.CreateAccount(ctx, f.user, ledger.NewAccount{Name: name, Type: typ, Subtype: sub, Currency: cur, OnBudget: onBudget})
		if err != nil {
			t.Fatalf("CreateAccount %s: %v", name, err)
		}
		return id
	}
	f.bank = mk("Rekening gaji", ledger.Asset, "bank", "IDR", true)
	f.ewallet = mk("E-wallet", ledger.Asset, "ewallet", "IDR", true)
	f.salary = mk("Gaji", ledger.Income, "salary", "IDR", false)
	f.food = mk("Makan", ledger.Expense, "food", "IDR", false)
	f.usd = mk("Tabungan USD", ledger.Asset, "bank", "USD", false)
	f.fxIDR = mk("Selisih kurs", ledger.Equity, "fx", "IDR", false)
	f.fxUSD = mk("Selisih kurs USD", ledger.Equity, "fx", "USD", false)
	return f
}

func (f fixture) balance(t *testing.T, id uuid.UUID) decimal.Decimal {
	t.Helper()
	accs, err := f.l.Accounts(context.Background(), f.user)
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range accs {
		if a.ID == id {
			return a.Balance
		}
	}
	t.Fatalf("akun %s tidak ada", id)
	return decimal.Zero
}

func (f fixture) envelope(t *testing.T, kind ledger.EnvelopeKind, id uuid.UUID) decimal.Decimal {
	t.Helper()
	envs, err := f.l.Envelopes(context.Background(), f.user)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range envs {
		if e.ID == id || (id == uuid.Nil && e.Kind == kind) {
			return e.Balance
		}
	}
	t.Fatalf("amplop %s/%s tidak ada", kind, id)
	return decimal.Zero
}

func salary(f fixture, amount, key string) ledger.NewEntry {
	return ledger.NewEntry{Date: day, Description: "Gaji November", IdempotencyKey: key, Postings: []ledger.Posting{
		{AccountID: f.bank, Amount: d(amount)}, {AccountID: f.salary, Amount: d(amount).Neg()},
	}}
}

func TestPostSalaryMirrorsIntoUnassigned(t *testing.T) {
	f := setup(t)
	if _, err := f.l.Post(context.Background(), f.user, salary(f, "18345678", "")); err != nil {
		t.Fatal(err)
	}
	if got := f.balance(t, f.bank); !got.Equal(d("18345678")) {
		t.Errorf("saldo rekening = %s", got)
	}
	if got := f.balance(t, f.salary); !got.Equal(d("18345678")) {
		t.Errorf("saldo pendapatan (natural) = %s", got)
	}
	if got := f.envelope(t, ledger.EnvelopeUnassigned, uuid.Nil); !got.Equal(d("18345678")) {
		t.Errorf("Belum dialokasikan = %s", got)
	}
}

func TestPostRejectsUnbalanced(t *testing.T) {
	f := setup(t)
	_, err := f.l.Post(context.Background(), f.user, ledger.NewEntry{Date: day, Description: "salah", Postings: []ledger.Posting{
		{AccountID: f.bank, Amount: d("100")}, {AccountID: f.salary, Amount: d("-99")},
	}})
	if !errors.Is(err, ledger.ErrUnbalanced) {
		t.Fatalf("err = %v, mau ErrUnbalanced", err)
	}
	if got := f.balance(t, f.bank); !got.IsZero() {
		t.Errorf("tidak boleh ada yang tertulis, saldo = %s", got)
	}
}

func TestPostBalancesPerCurrency(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	if _, err := f.l.Post(ctx, f.user, salary(f, "20000000", "")); err != nil {
		t.Fatal(err)
	}
	// IDR +100 dan USD −100 tidak seimbang walaupun totalnya nol.
	_, err := f.l.Post(ctx, f.user, ledger.NewEntry{Date: day, Description: "lintas mata uang", Postings: []ledger.Posting{
		{AccountID: f.usd, Amount: d("100")}, {AccountID: f.bank, Amount: d("-100")},
	}})
	if !errors.Is(err, ledger.ErrUnbalanced) {
		t.Fatalf("err = %v, mau ErrUnbalanced", err)
	}
	// Tukar Rp 16,2 jt → $1.000 lewat akun selisih kurs (TD §4.3).
	_, err = f.l.Post(ctx, f.user, ledger.NewEntry{Date: day, Description: "Tukar ke USD", Kind: ledger.KindFX, Postings: []ledger.Posting{
		{AccountID: f.usd, Amount: d("1000")}, {AccountID: f.fxUSD, Amount: d("-1000")},
		{AccountID: f.fxIDR, Amount: d("16200000")}, {AccountID: f.bank, Amount: d("-16200000")},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if got := f.balance(t, f.usd); !got.Equal(d("1000")) {
		t.Errorf("USD = %s", got)
	}
	if got := f.envelope(t, ledger.EnvelopeUnassigned, uuid.Nil); !got.Equal(d("3800000")) {
		t.Errorf("Belum dialokasikan = %s, mau 3.800.000", got)
	}
}

func TestPostIsIdempotent(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	a, err := f.l.Post(ctx, f.user, salary(f, "1000", "gaji-2026-11"))
	if err != nil {
		t.Fatal(err)
	}
	b, err := f.l.Post(ctx, f.user, salary(f, "1000", "gaji-2026-11"))
	if err != nil {
		t.Fatal(err)
	}
	if a != b {
		t.Errorf("id berbeda: %s vs %s", a, b)
	}
	if got := f.balance(t, f.bank); !got.Equal(d("1000")) {
		t.Errorf("gaji tercatat dua kali, saldo = %s", got)
	}
}

func TestSpendingComesOutOfEnvelopeAndMayOverspend(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	makan, err := f.l.CreateEnvelope(ctx, f.user, "Makan", ledger.EnvelopeSpending, 1)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.l.Post(ctx, f.user, salary(f, "100000", "")); err != nil {
		t.Fatal(err)
	}
	un, _ := f.l.UnassignedEnvelope(ctx, f.user)
	if err := f.l.Move(ctx, f.user, un, makan, d("30000"), day, "isi-makan"); err != nil {
		t.Fatal(err)
	}
	_, err = f.l.Post(ctx, f.user, ledger.NewEntry{Date: day, Description: "Makan siang", Envelope: makan, Postings: []ledger.Posting{
		{AccountID: f.food, Amount: d("50000")}, {AccountID: f.ewallet, Amount: d("-50000")},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if got := f.envelope(t, ledger.EnvelopeSpending, makan); !got.Equal(d("-20000")) {
		t.Errorf("amplop Makan = %s, mau -20.000 (jebol)", got)
	}
	if got := f.envelope(t, ledger.EnvelopeUnassigned, uuid.Nil); !got.Equal(d("70000")) {
		t.Errorf("Belum dialokasikan = %s", got)
	}
}

// Invarian ditegakkan database, bukan hanya kode Go: SQL langsung pun ditolak.
func TestDatabaseEnforcesInvariants(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	db := testDB(t)
	entryID, err := f.l.Post(ctx, f.user, salary(f, "5000", ""))
	if err != nil {
		t.Fatal(err)
	}

	t.Run("append-only", func(t *testing.T) {
		_, err := db.Exec(ctx, `UPDATE ledger.postings SET amount = 1 WHERE entry_id = $1`, entryID)
		if err == nil {
			t.Fatal("UPDATE posting seharusnya ditolak")
		}
	})

	t.Run("jurnal tidak seimbang", func(t *testing.T) {
		err := platform.InTx(ctx, db, func(tx pgxTx) error {
			var id uuid.UUID
			if err := tx.QueryRow(ctx, `INSERT INTO ledger.journal_entries (user_id, entry_date, description) VALUES ($1, $2, 'x') RETURNING id`, f.user, day).Scan(&id); err != nil {
				return err
			}
			_, err := tx.Exec(ctx, `INSERT INTO ledger.postings (entry_id, account_id, currency, amount) VALUES ($1, $2, 'IDR', 10), ($1, $3, 'IDR', -9)`, id, f.food, f.salary)
			return err
		})
		if err == nil {
			t.Fatal("commit jurnal tidak seimbang seharusnya gagal")
		}
	})

	t.Run("buku amplop tidak ikut", func(t *testing.T) {
		err := platform.InTx(ctx, db, func(tx pgxTx) error {
			var id uuid.UUID
			if err := tx.QueryRow(ctx, `INSERT INTO ledger.journal_entries (user_id, entry_date, description) VALUES ($1, $2, 'x') RETURNING id`, f.user, day).Scan(&id); err != nil {
				return err
			}
			_, err := tx.Exec(ctx, `INSERT INTO ledger.postings (entry_id, account_id, currency, amount) VALUES ($1, $2, 'IDR', 10), ($1, $3, 'IDR', -10)`, id, f.bank, f.salary)
			return err
		})
		if err == nil {
			t.Fatal("posting on-budget tanpa cermin amplop seharusnya gagal saat commit")
		}
	})
}
