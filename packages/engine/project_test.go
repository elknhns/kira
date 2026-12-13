//go:build !(js && wasm)

package engine

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"errors"
	"flag"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

var update = flag.Bool("update", false, "tulis ulang file .golden.json dari hasil Go native")

func TestAnnuityMatchesSpreadsheet(t *testing.T) {
	f, err := os.Open("testdata/annuity.csv")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	r := csv.NewReader(f)
	r.Comment = '#'
	rows, err := r.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range rows[1:] {
		loan, _ := strconv.ParseFloat(row[0], 64)
		rate, _ := strconv.ParseFloat(row[1], 64)
		months, _ := strconv.Atoi(row[2])
		want, _ := strconv.ParseFloat(row[3], 64)
		if got := Annuity(loan, rate, months); math.Abs(got-want) > 0.01 {
			t.Errorf("Annuity(%s, %s, %s) = %.4f, want %.2f", row[0], row[1], row[2], got, want)
		}
	}
}

func simple() Input {
	return Input{StartMonth: NewMonth(2026, 12), HorizonMonths: 12, Liquid: 100_000_000}
}

func last(r Result) Point { return r.Points[len(r.Points)-1] }

func TestCompoundsReturnMonthlyToTheAnnualRate(t *testing.T) {
	in := simple()
	in.AnnualReturn = 0.06
	r := mustProject(t, in)
	if got := last(r).Nominal; got != 106_000_000 {
		t.Fatalf("after 12 months = %.0f, want 106000000", got)
	}
	if len(r.Points) != 13 || r.Points[0].Month.String() != "2026-12" || last(r).Month.String() != "2027-12" {
		t.Fatalf("points span %s..%s (%d)", r.Points[0].Month, last(r).Month, len(r.Points))
	}
}

func TestRealValueDeflatesByInflation(t *testing.T) {
	in := simple()
	in.Inflation = 0.03
	r := mustProject(t, in)
	if got, want := last(r).Real, math.Round(100_000_000/1.03); got != want {
		t.Fatalf("real = %.0f, want %.0f", got, want)
	}
	if last(r).Nominal != 100_000_000 {
		t.Fatal("nominal must not change without return or saving")
	}
}

func TestFinishedInstallmentsBecomeSaving(t *testing.T) {
	in := simple()
	in.MonthlySaving = 1_000_000
	in.Installments = []Installment{{Name: "x", Monthly: 500_000, MonthsLeft: 4}}
	r := mustProject(t, in)
	// 12 × 1 jt + 8 bulan setelah lunas × 500 rb
	if got := last(r).Nominal; got != 100_000_000+12_000_000+4_000_000 {
		t.Fatalf("got %.0f", got)
	}
}

func TestGoalsAreCumulativeInOrder(t *testing.T) {
	in := simple()
	in.MonthlySaving = 10_000_000
	in.Goals = []Goal{{ID: "a", Target: 105_000_000}, {ID: "b", Target: 10_000_000}}
	r := mustProject(t, in)
	// a: saldo ≥ 105 jt di bulan 1; b: saldo ≥ 115 jt di bulan 2.
	if got := r.Goals[0].Month.String(); got != "2027-01" {
		t.Errorf("a hit %s", got)
	}
	if got := r.Goals[1].Month.String(); got != "2027-02" {
		t.Errorf("b hit %s", got)
	}
}

func TestInflationLinkedGoalIsReachedLater(t *testing.T) {
	in := simple()
	in.HorizonMonths = 60
	in.MonthlySaving = 2_000_000
	in.Inflation = 0.05
	in.Goals = []Goal{{ID: "g", Target: 150_000_000}}
	fixed := mustProject(t, in)
	in.Goals[0].InflationLinked = true
	linked := mustProject(t, in)
	if *linked.Goals[0].Month <= *fixed.Goals[0].Month {
		t.Fatalf("linked %s should be after fixed %s", linked.Goals[0].Month, fixed.Goals[0].Month)
	}
}

func TestGoalOnTrackComparesWithTargetMonth(t *testing.T) {
	in := simple()
	in.MonthlySaving = 1_000_000
	early, late := NewMonth(2027, 3), NewMonth(2027, 8)
	in.Goals = []Goal{{ID: "a", Target: 105_000_000, TargetMonth: &early}, {ID: "b", Target: 1, TargetMonth: &late}}
	r := mustProject(t, in) // a tercapai 2027-05 (terlambat), b 2027-05 (tepat waktu)
	if r.Goals[0].OnTrack || !r.Goals[1].OnTrack {
		t.Fatalf("on track = %v, %v", r.Goals[0].OnTrack, r.Goals[1].OnTrack)
	}
}

func TestKPRBuysWhenUpfrontAndReserveAreCovered(t *testing.T) {
	in := simple()
	in.HorizonMonths = 36
	in.MonthlySaving = 5_000_000
	in.Goals = []Goal{{ID: "emergency", Target: 50_000_000}}
	in.Events = []Event{{Type: EventKPR, Price: 500_000_000, DownPayment: 0.2, Costs: 0.05, AnnualRate: 0.08, Years: 10, ReserveGoal: "emergency"}}
	r := mustProject(t, in)
	k := r.KPR
	// Butuh 125 jt + 50 jt cadangan = 175 jt: 100 jt + 15 × 5 jt → bulan ke-15.
	if k.Month == nil || k.Month.String() != "2028-03" {
		t.Fatalf("bought %v", k.Month)
	}
	if k.Upfront != 125_000_000 || k.Loan != 400_000_000 || k.Monthly != math.Round(Annuity(400_000_000, 0.08, 120)) {
		t.Fatalf("kpr = %+v", *k)
	}
	if k.MonthsPaid != 36-15 {
		t.Fatalf("months paid = %d", k.MonthsPaid)
	}
	if got := r.Points[15].Nominal; got != 50_000_000 {
		t.Fatalf("balance right after purchase = %.0f, want reserve 50000000", got)
	}
	// Bulan berikutnya: tabungan 5 jt dikurangi angsuran (tanpa return).
	if got, want := r.Points[16].Nominal-r.Points[15].Nominal, 5_000_000-k.Monthly; math.Abs(got-want) > 1 {
		t.Fatalf("month after purchase grew %.0f, want %.0f", got, want)
	}
}

func TestKPRAtFixedMonthCanCauseShortfall(t *testing.T) {
	in := simple()
	m := NewMonth(2027, 2)
	in.Events = []Event{{Type: EventKPR, Month: &m, Price: 1_000_000_000, DownPayment: 0.2, AnnualRate: 0.08, Years: 15}}
	r := mustProject(t, in)
	if r.FirstShortfall == nil || r.FirstShortfall.String() != "2027-02" {
		t.Fatalf("shortfall = %v", r.FirstShortfall)
	}
}

func TestMarketDipCutsBalanceInThatMonth(t *testing.T) {
	in := simple()
	m := NewMonth(2027, 6)
	in.Events = []Event{{Type: EventMarketDip, Month: &m, Drop: 0.3}}
	r := mustProject(t, in)
	if r.Points[5].Nominal != 100_000_000 || r.Points[6].Nominal != 70_000_000 {
		t.Fatalf("before/after = %.0f / %.0f", r.Points[5].Nominal, r.Points[6].Nominal)
	}
}

func TestRejectsInvalidInput(t *testing.T) {
	cases := map[string]func(*Input){
		"horizon":   func(in *Input) { in.HorizonMonths = 0 },
		"return":    func(in *Input) { in.AnnualReturn = -1 },
		"dip month": func(in *Input) { in.Events = []Event{{Type: EventMarketDip, Drop: 0.3}} },
		"kpr years": func(in *Input) { in.Events = []Event{{Type: EventKPR, Price: 1, DownPayment: 0.2}} },
		"type":      func(in *Input) { in.Events = []Event{{Type: "lottery"}} },
	}
	for name, mutate := range cases {
		in := simple()
		mutate(&in)
		if _, err := Project(in); !errors.Is(err, ErrInvalidInput) {
			t.Errorf("%s: err = %v", name, err)
		}
	}
}

// TestFixtures menjalankan skenario di testdata/fixtures dan membandingkan JSON-nya dengan
// .golden.json. File yang sama dipakai test paritas WASM (scripts/parity.mjs).
func TestFixtures(t *testing.T) {
	inputs, _ := filepath.Glob("testdata/fixtures/*.input.json")
	if len(inputs) == 0 {
		t.Fatal("no fixtures")
	}
	for _, path := range inputs {
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		got, err := ProjectJSON(raw)
		if err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		golden := strings.TrimSuffix(path, ".input.json") + ".golden.json"
		if *update {
			if err := os.WriteFile(golden, got, 0o644); err != nil {
				t.Fatal(err)
			}
			continue
		}
		want, err := os.ReadFile(golden)
		if err != nil {
			t.Fatalf("%v (jalankan go test -update)", err)
		}
		if !bytes.Equal(got, want) {
			t.Errorf("%s berbeda dari golden; jalankan go test -update bila perubahannya disengaja", path)
		}
	}
}

func mustProject(t *testing.T, in Input) Result {
	t.Helper()
	r, err := Project(in)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func BenchmarkProject(b *testing.B) {
	raw, _ := os.ReadFile("testdata/fixtures/combined.input.json")
	var in Input
	if err := json.Unmarshal(raw, &in); err != nil {
		b.Fatal(err)
	}
	for b.Loop() {
		if _, err := Project(in); err != nil {
			b.Fatal(err)
		}
	}
}
