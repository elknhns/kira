package profile_test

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
	"kira/services/api/internal/profile"
)

type fixture struct {
	p *profile.Profile
	l *ledger.Ledger
	b *budget.Budget
}

func newFixture(t *testing.T) fixture {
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
	l := ledger.New(db)
	b := budget.New(db, l)
	return fixture{p: profile.New(db, l, b), l: l, b: b}
}

func d(s string) decimal.Decimal   { return decimal.RequireFromString(s) }
func dp(s string) *decimal.Decimal { v := d(s); return &v }

func valid() profile.Onboarding {
	return profile.Onboarding{
		Locale:    "id",
		Account:   profile.FirstAccount{Name: "Rekening gaji", Subtype: "bank", Balance: d("18600000"), OnBudget: true},
		PaydayDay: 25,
		Income:    d("18345678"),
		Envelopes: []profile.EnvelopePlan{
			{Name: "Makan", Kind: ledger.EnvelopeSpending, Monthly: dp("3000000")},
			{Name: "Kos", Kind: ledger.EnvelopeSpending, Monthly: dp("2500000")},
			{Name: "Dana darurat", Kind: ledger.EnvelopeGoal, Pct: dp("20")},
		},
	}
}

func TestOnboardCreatesEverythingOnceAndIsRetrySafe(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	user := uuid.New()

	s, err := f.p.Settings(ctx, user)
	if err != nil || s.Onboarded {
		t.Fatalf("user baru: onboarded=%v err=%v", s.Onboarded, err)
	}
	for range 2 { // panggilan kedua = klik ulang / retry setelah gagal
		if err := f.p.Onboard(ctx, user, valid()); err != nil {
			t.Fatal(err)
		}
	}

	accs, err := f.l.Accounts(ctx, user)
	if err != nil {
		t.Fatal(err)
	}
	byName := map[string]ledger.Account{}
	for _, a := range accs {
		if _, dup := byName[a.Name]; dup {
			t.Fatalf("akun %q dobel setelah retry", a.Name)
		}
		byName[a.Name] = a
	}
	if got := byName["Rekening gaji"]; !got.Balance.Equal(d("18600000")) || !got.OnBudget {
		t.Errorf("akun pertama: saldo %s on-budget %v", got.Balance, got.OnBudget)
	}
	if _, ok := byName["Gaji"]; !ok {
		t.Error("akun pendapatan Gaji tidak dibuat")
	}

	envs, err := f.l.Envelopes(ctx, user)
	if err != nil {
		t.Fatal(err)
	}
	named := 0
	for _, e := range envs {
		if e.Kind == ledger.EnvelopeSpending || e.Kind == ledger.EnvelopeGoal {
			named++
		}
	}
	if named != 3 {
		t.Errorf("amplop = %d, mau 3 (tanpa duplikat)", named)
	}

	rules, err := f.b.Rules(ctx, user)
	if err != nil || len(rules) != 1 {
		t.Fatalf("aturan = %d err=%v, mau 1", len(rules), err)
	}
	acts := rules[0].Actions
	if acts[0].Type != budget.FundBudgets || acts[0].MonthOffset != 1 || acts[1].Type != budget.AllocatePct {
		t.Errorf("aksi aturan tidak sesuai: %+v", acts)
	}

	s, err = f.p.Settings(ctx, user)
	if err != nil || !s.Onboarded || s.PaydayDay == nil || *s.PaydayDay != 25 || !s.ExpectedIncome.Equal(d("18345678")) {
		t.Fatalf("settings setelah onboarding: %+v err=%v", s, err)
	}
}

func TestOnboardRejectsBeforeWriting(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	cases := map[string]func(*profile.Onboarding){
		"bahasa":            func(o *profile.Onboarding) { o.Locale = "fr" },
		"kartu kredit":      func(o *profile.Onboarding) { o.Account.Subtype = "credit_card" },
		"saldo negatif":     func(o *profile.Onboarding) { o.Account.Balance = d("-1") },
		"tanggal 32":        func(o *profile.Onboarding) { o.PaydayDay = 32 },
		"gaji nol":          func(o *profile.Onboarding) { o.Income = decimal.Zero },
		"amplop off-budget": func(o *profile.Onboarding) { o.Account.OnBudget = false },
		"amplop dobel":      func(o *profile.Onboarding) { o.Envelopes[1].Name = " makan " },
		"dua-duanya":        func(o *profile.Onboarding) { o.Envelopes[0].Pct = dp("10") },
		"persen > 100":      func(o *profile.Onboarding) { o.Envelopes[2].Pct = dp("101") },
	}
	for name, mutate := range cases {
		user := uuid.New()
		o := valid()
		mutate(&o)
		if err := f.p.Onboard(ctx, user, o); !errors.Is(err, profile.ErrInvalid) {
			t.Errorf("%s: mau ErrInvalid, dapat %v", name, err)
		}
		if accs, _ := f.l.Accounts(ctx, user); len(accs) != 0 {
			t.Errorf("%s: %d akun tertulis padahal input ditolak", name, len(accs))
		}
	}
}

func TestNextPayday(t *testing.T) {
	d := func(s string) time.Time { v, _ := time.Parse("2006-01-02", s); return v }
	cases := []struct {
		day         int16
		today, want string
	}{
		{25, "2026-12-15", "2026-12-25"},
		{25, "2026-12-25", "2026-12-25"},
		{25, "2026-12-26", "2027-01-25"},
		{31, "2027-02-10", "2027-02-28"},
		{31, "2027-01-31", "2027-01-31"},
		{1, "2026-12-15", "2027-01-01"},
	}
	for _, c := range cases {
		if got := profile.NextPayday(c.day, d(c.today)); !got.Equal(d(c.want)) {
			t.Errorf("NextPayday(%d, %s) = %s, mau %s", c.day, c.today, got.Format("2006-01-02"), c.want)
		}
	}
}
