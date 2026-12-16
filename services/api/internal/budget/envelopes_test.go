package budget_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"kira/services/api/internal/budget"
	"kira/services/api/internal/ledger"
)

func TestManageEnvelopes(t *testing.T) {
	f := setup(t)
	ctx := context.Background()

	// Amplop baru masuk di urutan paling bawah.
	fun, err := f.b.CreateEnvelope(ctx, f.user, "Hiburan", ledger.EnvelopeSpending)
	if err != nil {
		t.Fatal(err)
	}
	order := func() []uuid.UUID {
		t.Helper()
		envs, err := f.l.Envelopes(ctx, f.user)
		if err != nil {
			t.Fatal(err)
		}
		var ids []uuid.UUID
		for _, e := range envs {
			if e.Kind == ledger.EnvelopeSpending || e.Kind == ledger.EnvelopeGoal {
				ids = append(ids, e.ID)
			}
		}
		return ids
	}
	if got := order(); got[len(got)-1] != fun {
		t.Fatalf("amplop baru harus terakhir, urutan %v", got)
	}

	if err := f.l.ReorderEnvelopes(ctx, f.user, []uuid.UUID{fun, f.kos, f.makan, f.dd, f.dp}); err != nil {
		t.Fatal(err)
	}
	if got := order(); got[0] != fun || got[1] != f.kos {
		t.Fatalf("urutan baru tidak tersimpan: %v", got)
	}
	// Id milik user lain menggagalkan seluruh pengurutan.
	if err := f.l.ReorderEnvelopes(ctx, f.user, []uuid.UUID{f.kos, uuid.New()}); !errors.Is(err, ledger.ErrNotFound) {
		t.Fatalf("id asing: err = %v", err)
	}
	if got := order(); got[0] != fun {
		t.Fatalf("pengurutan gagal tidak boleh mengubah apa pun: %v", got)
	}

	if err := f.l.RenameEnvelope(ctx, f.user, fun, "Nonton & main"); err != nil {
		t.Fatal(err)
	}
	if err := f.l.RenameEnvelope(ctx, uuid.New(), fun, "X"); !errors.Is(err, ledger.ErrNotFound) {
		t.Fatalf("ganti nama oleh user lain: err = %v", err)
	}

	// Saldo ≠ 0 → tidak bisa diarsipkan; pindahkan dulu ke Belum dialokasikan.
	unassigned, err := f.l.UnassignedEnvelope(ctx, f.user)
	if err != nil {
		t.Fatal(err)
	}
	today := day(time.December, 10)
	if err := f.l.Move(ctx, f.user, unassigned, fun, d("50000"), today, "m1"); err != nil {
		t.Fatal(err)
	}
	if err := f.b.ArchiveEnvelope(ctx, f.user, fun); !errors.Is(err, ledger.ErrEnvelopeNotEmpty) {
		t.Fatalf("arsip amplop bersaldo: err = %v", err)
	}
	if err := f.l.Move(ctx, f.user, fun, unassigned, d("50000"), today, "m2"); err != nil {
		t.Fatal(err)
	}
	if err := f.b.ArchiveEnvelope(ctx, f.user, fun); err != nil {
		t.Fatal(err)
	}
	for _, id := range order() {
		if id == fun {
			t.Fatal("amplop arsip masih tampil")
		}
	}
	// Amplop arsip tidak bisa menerima dana lagi.
	if err := f.l.Move(ctx, f.user, unassigned, fun, d("1"), today, "m3"); !errors.Is(err, ledger.ErrNotFound) {
		t.Fatalf("pindah ke amplop arsip: err = %v", err)
	}

	// Amplop yang dipakai aturan gajian tidak bisa diarsipkan, walau saldonya nol.
	if err := f.b.ArchiveEnvelope(ctx, f.user, f.dd); !errors.Is(err, budget.ErrEnvelopeInUse) {
		t.Fatalf("arsip amplop di aturan: err = %v", err)
	}
	// Belum dialokasikan bukan amplop yang bisa diarsipkan.
	if err := f.b.ArchiveEnvelope(ctx, f.user, unassigned); !errors.Is(err, ledger.ErrNotFound) {
		t.Fatalf("arsip Belum dialokasikan: err = %v", err)
	}

	// Budget bulanan per amplop; bulan lain tidak ikut berubah.
	if err := f.b.SetBudget(ctx, f.user, f.makan, day(time.January, 1).AddDate(1, 0, 0), d("2000000")); err != nil {
		t.Fatal(err)
	}
	jan, err := f.b.Envelopes(ctx, f.user, time.Date(2027, time.January, 15, 0, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	dec, err := f.b.Envelopes(ctx, f.user, day(time.December, 15))
	if err != nil {
		t.Fatal(err)
	}
	budgeted := func(v budget.MonthView, id uuid.UUID) string {
		for _, e := range v.Envelopes {
			if e.ID == id {
				return e.Budgeted.String()
			}
		}
		return "?"
	}
	if got := budgeted(jan, f.makan); got != "2000000" {
		t.Errorf("budget Januari = %s", got)
	}
	if got := budgeted(dec, f.makan); got != "1500000" {
		t.Errorf("budget Desember berubah: %s", got)
	}
	if jan.UnassignedID != unassigned {
		t.Errorf("UnassignedID = %v, mau %v", jan.UnassignedID, unassigned)
	}
}
