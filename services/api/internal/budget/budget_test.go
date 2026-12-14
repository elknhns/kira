package budget_test

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"kira/services/api/internal/budget"
	"kira/services/api/internal/ledger"
	"kira/services/api/internal/platform"
)

func d(s string) decimal.Decimal { return decimal.RequireFromString(s) }

func day(m time.Month, dd int) time.Time { return time.Date(2026, m, dd, 0, 0, 0, 0, time.UTC) }

type fixture struct {
	l                    *ledger.Ledger
	b                    *budget.Budget
	user                 uuid.UUID
	bank, salary, food   uuid.UUID
	kos, makan, dd, dp   uuid.UUID
	novSalary, decSalary uuid.UUID
	rule                 uuid.UUID
}

func setup(t *testing.T) fixture {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL tidak diisi")
	}
	ctx := context.Background()
	db, err := platform.Connect(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(db.Close)
	f := fixture{l: ledger.New(db), user: uuid.New()}
	f.b = budget.New(db, f.l)
	must := func(id uuid.UUID, err error) uuid.UUID {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		return id
	}
	f.bank = must(f.l.CreateAccount(ctx, f.user, ledger.NewAccount{Name: "Bank", Type: ledger.Asset, Subtype: "bank", Currency: "IDR", OnBudget: true}))
	f.salary = must(f.l.CreateAccount(ctx, f.user, ledger.NewAccount{Name: "Gaji", Type: ledger.Income, Subtype: "salary", Currency: "IDR"}))
	f.food = must(f.l.CreateAccount(ctx, f.user, ledger.NewAccount{Name: "Makan", Type: ledger.Expense, Subtype: "food", Currency: "IDR"}))
	f.kos = must(f.l.CreateEnvelope(ctx, f.user, "Kos", ledger.EnvelopeSpending, 1))
	f.makan = must(f.l.CreateEnvelope(ctx, f.user, "Makan", ledger.EnvelopeSpending, 2))
	f.dd = must(f.l.CreateEnvelope(ctx, f.user, "Dana darurat", ledger.EnvelopeGoal, 3))
	f.dp = must(f.l.CreateEnvelope(ctx, f.user, "DP rumah", ledger.EnvelopeGoal, 4))

	pay := func(date time.Time, key string) uuid.UUID {
		return must(f.l.Post(ctx, f.user, ledger.NewEntry{Date: date, Description: "Gaji", IdempotencyKey: key, Postings: []ledger.Posting{
			{AccountID: f.bank, Amount: d("10000000")}, {AccountID: f.salary, Amount: d("-10000000")},
		}}))
	}
	f.novSalary = pay(day(time.November, 25), "gaji-11")
	f.decSalary = pay(day(time.December, 1), "gaji-12-awal") // gaji kedua, dipakai untuk test Run kedua

	// Budget Desember (bulan setelah gajian November) untuk amplop spending.
	for env, amt := range map[uuid.UUID]string{f.kos: "2500000", f.makan: "1500000"} {
		if err := f.b.SetBudget(ctx, f.user, env, day(time.December, 1), d(amt)); err != nil {
			t.Fatal(err)
		}
	}
	f.rule = must(f.b.CreateRule(ctx, f.user, "Gajian", f.salary, []budget.Action{
		{Type: budget.FundBudgets, MonthOffset: 1},
		{Type: budget.AllocateRestPct, Envelope: f.dd, Pct: d("70")},
		{Type: budget.AllocateRestPct, Envelope: f.dp, Pct: d("30")},
	}))
	return f
}

func balances(t *testing.T, f fixture) map[uuid.UUID]decimal.Decimal {
	t.Helper()
	envs, err := f.l.Envelopes(context.Background(), f.user)
	if err != nil {
		t.Fatal(err)
	}
	out := map[uuid.UUID]decimal.Decimal{}
	for _, e := range envs {
		out[e.ID] = e.Balance
	}
	return out
}

func TestPreviewWritesNothingAndMatchesRun(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	before := balances(t, f)

	nov := day(time.November, 25)
	income := d("10000000")
	pv, err := f.b.Preview(ctx, f.user, f.rule, &income, &nov)
	if err != nil {
		t.Fatal(err)
	}
	// 10 jt − 4 jt budget = 6 jt sisa → 4,2 jt + 1,8 jt.
	if len(pv.Lines) != 4 || !pv.Lines[2].Amount.Equal(d("4200000")) || !pv.Lines[3].Amount.Equal(d("1800000")) || !pv.Leftover.IsZero() {
		t.Fatalf("preview = %+v", pv.Plan)
	}
	if after := balances(t, f); len(after) != len(before) || !after[f.dd].Equal(before[f.dd]) {
		t.Fatalf("preview menulis ke ledger: %v → %v", before, after)
	}

	run, err := f.b.Run(ctx, f.user, f.rule, f.novSalary)
	if err != nil {
		t.Fatal(err)
	}
	if run.Status != "posted" || run.Replayed || !run.Allocated.Equal(pv.Allocated) || !run.Date.Equal(nov) {
		t.Fatalf("run = %+v", run)
	}
	after := balances(t, f)
	for env, want := range map[uuid.UUID]string{f.kos: "2500000", f.makan: "1500000", f.dd: "4200000", f.dp: "1800000"} {
		if !after[env].Equal(d(want)) {
			t.Errorf("saldo amplop %s = %s, mau %s", env, after[env], want)
		}
	}
}

func TestRunIsIdempotentPerSalary(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	first, err := f.b.Run(ctx, f.user, f.rule, f.novSalary)
	if err != nil {
		t.Fatal(err)
	}
	snapshot := balances(t, f)
	again, err := f.b.Run(ctx, f.user, f.rule, f.novSalary)
	if err != nil {
		t.Fatal(err)
	}
	if !again.Replayed || again.ID != first.ID {
		t.Fatalf("run kedua = %+v, pertama = %+v", again, first)
	}
	if after := balances(t, f); !after[f.dd].Equal(snapshot[f.dd]) || !after[f.kos].Equal(snapshot[f.kos]) {
		t.Fatalf("run kedua mengubah saldo: %v → %v", snapshot, after)
	}

	// Gaji lain = trigger_ref lain = run baru. Budget Januari belum diisi, jadi semua ke tujuan.
	second, err := f.b.Run(ctx, f.user, f.rule, f.decSalary)
	if err != nil {
		t.Fatal(err)
	}
	if second.Replayed || !second.Allocated.Equal(d("10000000")) {
		t.Fatalf("run gaji kedua = %+v", second)
	}

	rules, err := f.b.Rules(ctx, f.user)
	if err != nil {
		t.Fatal(err)
	}
	if len(rules) != 1 || len(rules[0].Runs) != 2 || len(rules[0].Actions) != 3 {
		t.Fatalf("rules = %+v", rules)
	}
}

func TestRunRejectsForeignTriggersAndRules(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	if _, err := f.b.Run(ctx, f.user, f.rule, uuid.New()); !errors.Is(err, budget.ErrTriggerNotFound) {
		t.Errorf("jurnal asing: err = %v", err)
	}
	if _, err := f.b.Run(ctx, uuid.New(), f.rule, f.novSalary); !errors.Is(err, ledger.ErrNotFound) {
		t.Errorf("aturan user lain: err = %v", err)
	}
	if _, err := f.b.Preview(ctx, uuid.New(), f.rule, nil, nil); !errors.Is(err, ledger.ErrNotFound) {
		t.Errorf("preview aturan user lain: err = %v", err)
	}
	if _, err := f.b.CreateRule(ctx, f.user, "Salah", f.food, []budget.Action{{Type: budget.FundBudgets}}); !errors.Is(err, ledger.ErrNotFound) {
		t.Errorf("pemicu akun beban: err = %v", err)
	}
}

func TestPreviewDefaultsToNextPayday(t *testing.T) {
	f := setup(t)
	pv, err := f.b.Preview(context.Background(), f.user, f.rule, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	// Gaji terakhir 1 Des → gajian berikutnya 1 Jan; budget Februari kosong, jadi tidak ada baris budget.
	if pv.Basis != budget.BasisNextPayday || !pv.Date.Equal(time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)) || len(pv.Lines) != 2 {
		t.Fatalf("preview = %+v", pv)
	}
}

func TestEnvelopesMonthViewBalancesBothBooks(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	if _, err := f.b.Run(ctx, f.user, f.rule, f.novSalary); err != nil {
		t.Fatal(err)
	}
	if _, err := f.l.Post(ctx, f.user, ledger.NewEntry{Date: day(time.December, 5), Description: "Makan", Envelope: f.makan, Postings: []ledger.Posting{
		{AccountID: f.food, Amount: d("400000")}, {AccountID: f.bank, Amount: d("-400000")},
	}}); err != nil {
		t.Fatal(err)
	}
	v, err := f.b.Envelopes(ctx, f.user, day(time.December, 14))
	if err != nil {
		t.Fatal(err)
	}
	sum := v.Unassigned
	var makan budget.EnvelopeMonth
	for _, e := range v.Envelopes {
		sum = sum.Add(e.Balance)
		if e.ID == f.makan {
			makan = e
		}
	}
	if !sum.Equal(v.OnBudgetTotal) || !v.OnBudgetTotal.Equal(d("19600000")) {
		t.Errorf("Σ amplop %s ≠ on-budget %s", sum, v.OnBudgetTotal)
	}
	if !makan.Budgeted.Equal(d("1500000")) || !makan.Activity.Equal(d("-400000")) || !makan.Balance.Equal(d("1100000")) {
		t.Errorf("makan = %+v", makan)
	}
	if !v.Month.Equal(day(time.December, 1)) {
		t.Errorf("month = %s", v.Month)
	}
}
