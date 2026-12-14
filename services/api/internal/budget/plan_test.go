package budget

import (
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"kira/services/api/internal/ledger"
)

func d(s string) decimal.Decimal { return decimal.RequireFromString(s) }

var payday = time.Date(2026, 11, 25, 0, 0, 0, 0, time.UTC)

func TestMakePlanSplitsInOrderAndFloorsToRupiah(t *testing.T) {
	kos, makan, inv, dd, dp, nikah := uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New()
	actions := []Action{
		{Type: FundBudgets, MonthOffset: 1},
		{Type: AllocateFixed, Envelope: inv, Amount: d("4000000")},
		{Type: AllocateRestPct, Envelope: dd, Pct: d("40")},
		{Type: AllocateRestPct, Envelope: dp, Pct: d("40")},
		{Type: AllocateRestPct, Envelope: nikah, Pct: d("20")},
	}
	var askedOffset int
	budgets := func(offset int) []BudgetLine {
		askedOffset = offset
		return []BudgetLine{{kos, d("2500000")}, {makan, d("1250000")}}
	}
	p := MakePlan(d("18345678"), payday, actions, budgets)

	if askedOffset != 1 {
		t.Errorf("budget diminta untuk offset %d, mau 1", askedOffset)
	}
	// Sisa setelah budget & investasi = 18.345.678 − 3.750.000 − 4.000.000 = 10.595.678.
	want := []string{"2500000", "1250000", "4000000", "4238271", "4238271", "2119135"}
	if len(p.Lines) != len(want) {
		t.Fatalf("lines = %+v", p.Lines)
	}
	for i, w := range want {
		if !p.Lines[i].Amount.Equal(d(w)) || !p.Lines[i].Requested.Equal(d(w)) {
			t.Errorf("baris %d = %s (diminta %s), mau %s", i, p.Lines[i].Amount, p.Lines[i].Requested, w)
		}
	}
	// 40% dari 10.595.678 = 4.238.271,2 → dibulatkan ke bawah; pecahannya tetap di Belum dialokasikan.
	if !p.Leftover.Equal(d("1")) || !p.Allocated.Add(p.Leftover).Equal(p.Income) {
		t.Errorf("leftover = %s, allocated = %s", p.Leftover, p.Allocated)
	}
	if !p.Short().IsZero() {
		t.Errorf("short = %s", p.Short())
	}
}

func TestMakePlanNeverAllocatesMoreThanIncome(t *testing.T) {
	a, b := uuid.New(), uuid.New()
	p := MakePlan(d("5000000"), payday, []Action{
		{Type: AllocateFixed, Envelope: a, Amount: d("4000000")},
		{Type: AllocatePct, Envelope: b, Pct: d("50")}, // minta 2,5 jt, sisa cuma 1 jt
		{Type: AllocateRestPct, Envelope: a, Pct: d("100")},
	}, func(int) []BudgetLine { return nil })

	if !p.Lines[1].Requested.Equal(d("2500000")) || !p.Lines[1].Amount.Equal(d("1000000")) {
		t.Errorf("baris pct = %+v", p.Lines[1])
	}
	if !p.Lines[2].Amount.IsZero() || !p.Leftover.IsZero() || !p.Allocated.Equal(d("5000000")) {
		t.Errorf("plan = %+v", p)
	}
	if !p.Short().Equal(d("1500000")) {
		t.Errorf("short = %s", p.Short())
	}
}

func TestValidate(t *testing.T) {
	spend, goal, pool := uuid.New(), uuid.New(), uuid.New()
	kinds := map[uuid.UUID]ledger.EnvelopeKind{spend: ledger.EnvelopeSpending, goal: ledger.EnvelopeGoal, pool: ledger.EnvelopeUnassigned}
	ok := []Action{{Type: FundBudgets, MonthOffset: 1}, {Type: AllocateRestPct, Envelope: goal, Pct: d("100")}}
	if err := validate(ok, kinds); err != nil {
		t.Fatalf("aturan valid ditolak: %v", err)
	}
	for name, acts := range map[string][]Action{
		"kosong":             nil,
		"amplop asing":       {{Type: AllocateFixed, Envelope: uuid.New(), Amount: d("1")}},
		"belum dialokasikan": {{Type: AllocateFixed, Envelope: pool, Amount: d("1")}},
		"nominal nol":        {{Type: AllocateFixed, Envelope: spend, Amount: d("0")}},
		"persen > 100":       {{Type: AllocatePct, Envelope: spend, Pct: d("100.5")}},
		"total persen > 100": {{Type: AllocatePct, Envelope: spend, Pct: d("60")}, {Type: AllocatePct, Envelope: goal, Pct: d("41")}},
		"offset 2":           {{Type: FundBudgets, MonthOffset: 2}},
		"jenis asing":        {{Type: "allocate_magic", Envelope: spend}},
	} {
		if err := validate(acts, kinds); !errors.Is(err, ErrInvalidRule) {
			t.Errorf("%s: err = %v", name, err)
		}
	}
}

func TestActionJSONRoundTrip(t *testing.T) {
	env := uuid.New()
	in := []Action{
		{Type: FundBudgets, MonthOffset: 1},
		{Type: AllocateFixed, Envelope: env, Amount: d("4000000")},
		{Type: AllocateRestPct, Envelope: env, Pct: d("2.5")},
	}
	raw, err := json.Marshal(in)
	if err != nil {
		t.Fatal(err)
	}
	want := `[{"type":"fund_budgets","month_offset":1},{"type":"allocate_fixed","envelope_id":"` + env.String() + `","amount":"4000000"},{"type":"allocate_rest_pct","envelope_id":"` + env.String() + `","pct":"2.5"}]`
	if string(raw) != want {
		t.Fatalf("json = %s", raw)
	}
	var out []Action
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatal(err)
	}
	if out[1].Envelope != env || !out[1].Amount.Equal(d("4000000")) || !out[2].Pct.Equal(d("2.5")) || out[0].MonthOffset != 1 {
		t.Fatalf("round trip = %+v", out)
	}
}
