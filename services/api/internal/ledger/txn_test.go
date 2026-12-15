package ledger_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"kira/services/api/internal/ledger"
)

func TestRecordExpenseIncomeTransfer(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	makan, err := f.l.CreateEnvelope(ctx, f.user, "Makan", ledger.EnvelopeSpending, 1)
	if err != nil {
		t.Fatal(err)
	}
	rec := func(tx ledger.Txn) uuid.UUID {
		t.Helper()
		if tx.Date.IsZero() {
			tx.Date = day
		}
		id, err := f.l.Record(ctx, f.user, tx)
		if err != nil {
			t.Fatalf("Record %s: %v", tx.Kind, err)
		}
		return id
	}

	rec(ledger.Txn{Kind: ledger.TxnIncome, Amount: d("10000000"), Account: f.bank, Category: f.salary, IdempotencyKey: "gaji-1"})
	// Klik ganda: key sama tidak mencatat dua kali.
	rec(ledger.Txn{Kind: ledger.TxnIncome, Amount: d("10000000"), Account: f.bank, Category: f.salary, IdempotencyKey: "gaji-1"})
	if got := f.balance(t, f.bank); !got.Equal(d("10000000")) {
		t.Fatalf("saldo bank setelah gaji = %s", got)
	}

	rec(ledger.Txn{Kind: ledger.TxnExpense, Amount: d("45000"), Account: f.bank, Category: f.food, Envelope: makan, Note: "Nasi padang"})
	if got := f.envelope(t, "", makan); !got.Equal(d("-45000")) {
		t.Errorf("amplop Makan = %s, mau -45000 (boleh jebol)", got)
	}
	if got := f.envelope(t, ledger.EnvelopeUnassigned, uuid.Nil); !got.Equal(d("10000000")) {
		t.Errorf("Belum dialokasikan = %s, mau tetap 10000000", got)
	}

	// Transfer antar akun on-budget: amplop tidak berubah.
	rec(ledger.Txn{Kind: ledger.TxnTransfer, Amount: d("500000"), Account: f.bank, ToAccount: f.ewallet})
	if got := f.balance(t, f.ewallet); !got.Equal(d("500000")) {
		t.Errorf("saldo e-wallet = %s", got)
	}

	// Tukar valas: tiap mata uang seimbang lewat akun selisih kurs.
	rec(ledger.Txn{Kind: ledger.TxnTransfer, Amount: d("1640000"), Account: f.bank, ToAccount: f.usd, ToAmount: d("100")})
	if got := f.balance(t, f.usd); !got.Equal(d("100")) {
		t.Errorf("saldo USD = %s, mau 100", got)
	}

	cats, err := f.l.Categories(ctx, f.user)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range cats {
		if c.ID == f.food && c.LastEnvelope != makan {
			t.Errorf("amplop terakhir Makan = %s, mau %s", c.LastEnvelope, makan)
		}
	}

	page, err := f.l.Entries(ctx, f.user, ledger.EntryFilter{AccountID: f.food})
	if err != nil || len(page.Entries) != 1 || page.Entries[0].Description != "Nasi padang" {
		t.Errorf("filter kategori Makan: %v %+v", err, page.Entries)
	}
	later := day.AddDate(0, 0, 1)
	page, err = f.l.Entries(ctx, f.user, ledger.EntryFilter{From: &later})
	if err != nil || len(page.Entries) != 0 {
		t.Errorf("filter tanggal setelah hari ini: %v %d jurnal", err, len(page.Entries))
	}
}

func TestRecordRejects(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	other := uuid.New()
	cases := []struct {
		name string
		tx   ledger.Txn
		want error
	}{
		{"nominal nol", ledger.Txn{Kind: ledger.TxnExpense, Amount: d("0"), Account: f.bank, Category: f.food}, ledger.ErrInvalidEntry},
		{"kategori salah jenis", ledger.Txn{Kind: ledger.TxnExpense, Amount: d("1"), Account: f.bank, Category: f.salary}, ledger.ErrInvalidEntry},
		{"akun sumber kategori", ledger.Txn{Kind: ledger.TxnExpense, Amount: d("1"), Account: f.food, Category: f.food}, ledger.ErrInvalidEntry},
		{"transfer ke diri sendiri", ledger.Txn{Kind: ledger.TxnTransfer, Amount: d("1"), Account: f.bank, ToAccount: f.bank}, ledger.ErrInvalidEntry},
		{"valas tanpa nominal diterima", ledger.Txn{Kind: ledger.TxnTransfer, Amount: d("1"), Account: f.bank, ToAccount: f.usd}, ledger.ErrInvalidEntry},
		{"kategori IDR dari akun USD", ledger.Txn{Kind: ledger.TxnExpense, Amount: d("1"), Account: f.usd, Category: f.food}, ledger.ErrCurrencyMismatch},
		{"akun bukan miliknya", ledger.Txn{Kind: ledger.TxnExpense, Amount: d("1"), Account: other, Category: f.food}, ledger.ErrNotFound},
		{"jenis tak dikenal", ledger.Txn{Kind: "gift", Amount: d("1"), Account: f.bank, Category: f.food}, ledger.ErrInvalidEntry},
	}
	for _, c := range cases {
		c.tx.Date = time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
		if _, err := f.l.Record(ctx, f.user, c.tx); !errors.Is(err, c.want) {
			t.Errorf("%s: mau %v, dapat %v", c.name, c.want, err)
		}
	}
}

func TestCreateCategoryIsIdempotentByName(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	a, err := f.l.CreateCategory(ctx, f.user, "Kopi", ledger.Expense, "")
	if err != nil {
		t.Fatal(err)
	}
	b, err := f.l.CreateCategory(ctx, f.user, " kopi ", ledger.Expense, "")
	if err != nil || a != b {
		t.Errorf("nama sama: %v, %s ≠ %s", err, a, b)
	}
	if _, err := f.l.CreateCategory(ctx, f.user, "Aset?", ledger.Asset, ""); !errors.Is(err, ledger.ErrInvalidEntry) {
		t.Errorf("kategori aset: mau ErrInvalidEntry, dapat %v", err)
	}
}
