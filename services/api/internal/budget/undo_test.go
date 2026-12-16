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

func TestPendingRunUndoAndRerun(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	rules, err := f.b.Rules(ctx, f.user)
	if err != nil {
		t.Fatal(err)
	}
	rule := rules[0]

	// Sejak 1 Nov: dua gaji menunggu, terbaru dulu. Sejak 30 Nov: hanya gaji Desember.
	pending, err := f.b.Pending(ctx, f.user, rule, day(time.November, 1))
	if err != nil {
		t.Fatal(err)
	}
	if len(pending) != 2 || pending[0].EntryID != f.decSalary || pending[1].EntryID != f.novSalary {
		t.Fatalf("pending = %+v", pending)
	}
	if pending, _ = f.b.Pending(ctx, f.user, rule, day(time.November, 30)); len(pending) != 1 {
		t.Fatalf("pending sejak 30 Nov = %+v", pending)
	}

	// Dry-run untuk jurnal yang tercatat = persis yang ditulis Run.
	pv, err := f.b.PreviewEntry(ctx, f.user, f.rule, f.novSalary)
	if err != nil {
		t.Fatal(err)
	}
	if pv.Basis != budget.BasisRecorded {
		t.Errorf("basis = %s", pv.Basis)
	}
	before := balances(t, f)
	run, err := f.b.Run(ctx, f.user, f.rule, f.novSalary)
	if err != nil {
		t.Fatal(err)
	}
	if !run.Allocated.Equal(pv.Allocated) || len(run.Lines) != len(pv.Lines) || run.Attempt != 1 {
		t.Fatalf("run = %+v, preview = %+v", run, pv.Plan)
	}
	if pending, _ = f.b.Pending(ctx, f.user, rule, day(time.November, 1)); len(pending) != 1 || pending[0].EntryID != f.decSalary {
		t.Fatalf("gaji yang sudah dijalankan masih menunggu: %+v", pending)
	}

	// Batalkan: saldo amplop kembali seperti sebelum run, dan gaji menunggu lagi.
	today := day(time.December, 10)
	undone, err := f.b.Undo(ctx, f.user, f.rule, run.ID, today)
	if err != nil {
		t.Fatal(err)
	}
	if undone.RevertedAt == nil {
		t.Fatalf("undo = %+v", undone)
	}
	after := balances(t, f)
	for env, b := range before {
		if !after[env].Equal(b) {
			t.Errorf("amplop %s = %s setelah undo, mau %s", env, after[env], b)
		}
	}
	again, err := f.b.Undo(ctx, f.user, f.rule, run.ID, today)
	if err != nil || again.RevertedAt == nil {
		t.Fatalf("undo kedua: %+v, %v", again, err)
	}
	if after2 := balances(t, f); !after2[f.dd].Equal(before[f.dd]) {
		t.Fatalf("undo kedua membalik dua kali: %v", after2)
	}
	if pending, _ = f.b.Pending(ctx, f.user, rule, day(time.November, 1)); len(pending) != 2 {
		t.Fatalf("gaji yang dibatalkan harus menunggu lagi: %+v", pending)
	}

	// Ubah aturan, jalankan ulang: attempt 2 memakai aksi baru.
	if err := f.b.UpdateRule(ctx, f.user, f.rule, "Gajian baru", f.salary, []budget.Action{
		{Type: budget.AllocateFixed, Envelope: f.dd, Amount: d("1000000")},
	}, true); err != nil {
		t.Fatal(err)
	}
	rerun, err := f.b.Run(ctx, f.user, f.rule, f.novSalary)
	if err != nil {
		t.Fatal(err)
	}
	if rerun.Attempt != 2 || rerun.Replayed || !rerun.Allocated.Equal(d("1000000")) {
		t.Fatalf("rerun = %+v", rerun)
	}
	if got := balances(t, f)[f.dd]; !got.Equal(before[f.dd].Add(d("1000000"))) {
		t.Errorf("Dana darurat = %s setelah rerun", got)
	}
	if replay, _ := f.b.Run(ctx, f.user, f.rule, f.novSalary); !replay.Replayed || replay.ID != rerun.ID {
		t.Fatalf("run ketiga harus replay attempt 2: %+v", replay)
	}
	rules, _ = f.b.Rules(ctx, f.user)
	if rules[0].Name != "Gajian baru" || len(rules[0].Runs) != 2 {
		t.Fatalf("aturan = %+v", rules[0])
	}

	// Aturan nonaktif: tidak ada gaji menunggu, run ditolak.
	if err := f.b.UpdateRule(ctx, f.user, f.rule, "Gajian baru", f.salary, rules[0].Actions, false); err != nil {
		t.Fatal(err)
	}
	rules, _ = f.b.Rules(ctx, f.user)
	if pending, _ = f.b.Pending(ctx, f.user, rules[0], day(time.November, 1)); len(pending) != 0 {
		t.Errorf("aturan nonaktif masih menawarkan gaji: %+v", pending)
	}
	if _, err := f.b.Run(ctx, f.user, f.rule, f.decSalary); !errors.Is(err, budget.ErrInvalidRule) {
		t.Errorf("run aturan nonaktif: err = %v", err)
	}
}

func TestUndoAndUpdateRejectOtherUsers(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	run, err := f.b.Run(ctx, f.user, f.rule, f.novSalary)
	if err != nil {
		t.Fatal(err)
	}
	stranger := uuid.New()
	if _, err := f.b.Undo(ctx, stranger, f.rule, run.ID, day(time.December, 10)); !errors.Is(err, ledger.ErrNotFound) {
		t.Errorf("undo oleh user lain: err = %v", err)
	}
	if _, err := f.b.Undo(ctx, f.user, f.rule, uuid.New(), day(time.December, 10)); !errors.Is(err, ledger.ErrNotFound) {
		t.Errorf("undo run tak dikenal: err = %v", err)
	}
	if err := f.b.UpdateRule(ctx, stranger, f.rule, "X", f.salary, []budget.Action{{Type: budget.FundBudgets}}, true); !errors.Is(err, ledger.ErrNotFound) {
		t.Errorf("ubah aturan user lain: err = %v", err)
	}
	// Aksi ke amplop milik orang lain ditolak sebagai aturan tidak valid.
	if err := f.b.UpdateRule(ctx, f.user, f.rule, "X", f.salary, []budget.Action{{Type: budget.AllocateFixed, Envelope: uuid.New(), Amount: d("1")}}, true); !errors.Is(err, budget.ErrInvalidRule) {
		t.Errorf("amplop asing: err = %v", err)
	}
}

func TestSkipStopsOfferingWithoutMovingMoney(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	before := balances(t, f)
	skipped, err := f.b.Skip(ctx, f.user, f.rule, f.decSalary)
	if err != nil {
		t.Fatal(err)
	}
	if skipped.Status != "skipped" || !skipped.Allocated.IsZero() || !skipped.Leftover.Equal(d("10000000")) {
		t.Fatalf("skip = %+v", skipped)
	}
	if after := balances(t, f); !after[f.dd].Equal(before[f.dd]) || !after[f.kos].Equal(before[f.kos]) {
		t.Fatalf("skip memindah uang: %v → %v", before, after)
	}
	rules, _ := f.b.Rules(ctx, f.user)
	pending, _ := f.b.Pending(ctx, f.user, rules[0], day(time.November, 30))
	if len(pending) != 0 {
		t.Fatalf("gaji yang dilewati masih ditawarkan: %+v", pending)
	}
	// Run setelah skip = replay skip (satu keputusan aktif per gaji); undo membuka lagi.
	if again, _ := f.b.Run(ctx, f.user, f.rule, f.decSalary); !again.Replayed || again.Status != "skipped" {
		t.Fatalf("run setelah skip = %+v", again)
	}
	if _, err := f.b.Undo(ctx, f.user, f.rule, skipped.ID, day(time.December, 10)); err != nil {
		t.Fatal(err)
	}
	if pending, _ = f.b.Pending(ctx, f.user, rules[0], day(time.November, 30)); len(pending) != 1 {
		t.Fatalf("setelah undo skip, gaji harus ditawarkan lagi: %+v", pending)
	}
}
