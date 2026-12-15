package ledger_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	"kira/services/api/internal/ledger"
)

func TestRenameAndArchiveAccount(t *testing.T) {
	f := setup(t)
	ctx := context.Background()

	if err := f.l.RenameAccount(ctx, f.user, f.ewallet, "GoPay"); err != nil {
		t.Fatal(err)
	}
	if err := f.l.RenameAccount(ctx, uuid.New(), f.ewallet, "Punya orang"); !errors.Is(err, ledger.ErrNotFound) {
		t.Errorf("ubah nama akun user lain: mau ErrNotFound, dapat %v", err)
	}

	// Bersaldo: tidak boleh diarsipkan.
	if _, err := f.l.Post(ctx, f.user, salary(f, "1000000", "")); err != nil {
		t.Fatal(err)
	}
	if err := f.l.ArchiveAccount(ctx, f.user, f.bank); !errors.Is(err, ledger.ErrAccountNotEmpty) {
		t.Errorf("arsip akun bersaldo: mau ErrAccountNotEmpty, dapat %v", err)
	}
	if err := f.l.ArchiveAccount(ctx, uuid.New(), f.ewallet); !errors.Is(err, ledger.ErrNotFound) {
		t.Errorf("arsip akun user lain: mau ErrNotFound, dapat %v", err)
	}

	// Saldo nol: diarsipkan, hilang dari daftar, dan tidak bisa diposting lagi.
	if err := f.l.ArchiveAccount(ctx, f.user, f.ewallet); err != nil {
		t.Fatal(err)
	}
	accs, err := f.l.Accounts(ctx, f.user)
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range accs {
		if a.ID == f.ewallet {
			t.Fatal("akun arsip masih muncul di daftar")
		}
	}
	_, err = f.l.Post(ctx, f.user, ledger.NewEntry{Date: day, Description: "x", Postings: []ledger.Posting{
		{AccountID: f.ewallet, Amount: d("1")}, {AccountID: f.salary, Amount: d("-1")},
	}})
	if !errors.Is(err, ledger.ErrAccountClosed) {
		t.Errorf("posting ke akun arsip: mau ErrAccountClosed, dapat %v", err)
	}
	if err := f.l.ArchiveAccount(ctx, f.user, f.ewallet); !errors.Is(err, ledger.ErrNotFound) {
		t.Errorf("arsip dua kali: mau ErrNotFound, dapat %v", err)
	}
}
