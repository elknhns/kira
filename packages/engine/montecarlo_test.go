//go:build !(js && wasm)

package engine

import (
	"bytes"
	"encoding/json"
	"errors"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLumpSumIsInflationLinked(t *testing.T) {
	in := simple()
	in.Inflation = 0.12
	m := NewMonth(2027, 12)
	in.Events = []Event{{Type: EventLumpSum, Month: &m, Amount: -10_000_000}}
	r := mustProject(t, in)
	if got := last(r).Nominal; math.Abs(got-(100_000_000-11_200_000)) > 1 {
		t.Fatalf("saldo akhir = %.0f, mau 88800000 (10 juta × inflasi 12%%)", got)
	}
}

func TestMonthlyChangeRunsForMonths(t *testing.T) {
	in := simple()
	in.MonthlySaving = 1_000_000
	m := NewMonth(2027, 3)
	in.Events = []Event{{Type: EventMonthlyChange, Month: &m, Amount: -400_000, Months: 4}}
	r := mustProject(t, in)
	// 12 bulan × 1 juta, dikurangi 4 × 400 ribu (Mar–Jun 2027).
	if got := last(r).Nominal; got != 100_000_000+12_000_000-1_600_000 {
		t.Fatalf("saldo akhir = %.0f", got)
	}
}

func mcInput(t *testing.T) MCInput {
	t.Helper()
	raw, err := os.ReadFile("testdata/montecarlo/combined.input.json")
	if err != nil {
		t.Fatal(err)
	}
	var mc MCInput
	if err := json.Unmarshal(raw, &mc); err != nil {
		t.Fatal(err)
	}
	return mc
}

func TestMonteCarloWithoutVolatilityEqualsProjection(t *testing.T) {
	mc := mcInput(t)
	mc.Volatility, mc.Paths = 0, MinPaths
	res, err := MonteCarlo(mc)
	if err != nil {
		t.Fatal(err)
	}
	proj := mustProject(t, mc.Input)
	for k, b := range res.Bands {
		want := proj.Points[k].Nominal
		if math.Abs(b.P10-want) > 1 || math.Abs(b.P90-want) > 1 {
			t.Fatalf("bulan %s: band %.0f..%.0f, proyeksi %.0f", b.Month, b.P10, b.P90, want)
		}
	}
	for i, g := range res.Goals {
		hit := proj.Goals[i]
		want := 0.0
		if hit.Month != nil && hit.OnTrack {
			want = 1
		}
		if g.Probability != want {
			t.Errorf("tujuan %s: peluang %.2f, mau %.0f", g.ID, g.Probability, want)
		}
	}
}

func TestMonteCarloIsRepeatableAndOrdered(t *testing.T) {
	mc := mcInput(t)
	a, _ := MonteCarlo(mc)
	b, _ := MonteCarlo(mc)
	if !bytes.Equal(a.AppendJSON(nil), b.AppendJSON(nil)) {
		t.Fatal("seed sama harus menghasilkan hasil sama")
	}
	mc.Seed++
	c, _ := MonteCarlo(mc)
	if bytes.Equal(a.AppendJSON(nil), c.AppendJSON(nil)) {
		t.Fatal("seed berbeda seharusnya menghasilkan jalur berbeda")
	}
	for _, band := range a.Bands {
		if band.P10 > band.P50 || band.P50 > band.P90 {
			t.Fatalf("persentil tidak urut di %s: %.0f %.0f %.0f", band.Month, band.P10, band.P50, band.P90)
		}
	}
	end := a.Bands[len(a.Bands)-1]
	if end.P90-end.P10 <= 0 {
		t.Fatal("volatilitas 12% harus melebarkan band")
	}
	for _, g := range a.Goals {
		if g.Probability < 0 || g.Probability > 1 {
			t.Fatalf("peluang %s = %f", g.ID, g.Probability)
		}
	}
}

func TestMonteCarloWiderWithMoreVolatility(t *testing.T) {
	mc := mcInput(t)
	spread := func(v float64) float64 {
		mc.Volatility = v
		r, err := MonteCarlo(mc)
		if err != nil {
			t.Fatal(err)
		}
		end := r.Bands[len(r.Bands)-1]
		return end.P90 - end.P10
	}
	if lo, hi := spread(0.05), spread(0.2); hi <= lo {
		t.Fatalf("spread vol 20%% (%.0f) harus > vol 5%% (%.0f)", hi, lo)
	}
}

func TestMonteCarloRejectsInvalidOptions(t *testing.T) {
	for _, mut := range []func(*MCInput){
		func(m *MCInput) { m.Paths = 10 },
		func(m *MCInput) { m.Paths = MaxPaths + 1 },
		func(m *MCInput) { m.Volatility = -0.1 },
		func(m *MCInput) { m.Volatility = 0.9 },
		func(m *MCInput) { m.Input.HorizonMonths = 0 },
	} {
		mc := mcInput(t)
		mut(&mc)
		if _, err := MonteCarlo(mc); !errors.Is(err, ErrInvalidInput) {
			t.Errorf("err = %v, mau ErrInvalidInput", err)
		}
	}
}

// TestMonteCarloFixtures: seperti TestFixtures, untuk testdata/montecarlo (juga dipakai parity.mjs).
func TestMonteCarloFixtures(t *testing.T) {
	inputs, _ := filepath.Glob("testdata/montecarlo/*.input.json")
	if len(inputs) == 0 {
		t.Fatal("no fixtures")
	}
	for _, path := range inputs {
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		got, err := MonteCarloJSON(raw)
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

func BenchmarkMonteCarlo1000(b *testing.B) {
	raw, _ := os.ReadFile("testdata/montecarlo/combined.input.json")
	var mc MCInput
	if err := json.Unmarshal(raw, &mc); err != nil {
		b.Fatal(err)
	}
	mc.Paths = 1000
	for b.Loop() {
		if _, err := MonteCarlo(mc); err != nil {
			b.Fatal(err)
		}
	}
}
