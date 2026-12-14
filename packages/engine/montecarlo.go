package engine

import (
	"math"
	"math/rand/v2"
	"slices"
)

// MCInput: skenario + parameter Monte Carlo.
type MCInput struct {
	Input Input `json:"input"`
	// Paths: jumlah jalur acak (MinPaths..MaxPaths).
	Paths int `json:"paths"`
	// Seed: hasil sama untuk seed yang sama (di Go native maupun WASM).
	Seed uint64 `json:"seed"`
	// Volatility: simpangan baku return tahunan, mis. 0.10. Return rata-rata tetap AnnualReturn.
	Volatility float64 `json:"volatility"`
}

const (
	MinPaths      = 100
	MaxPaths      = 5000
	MaxVolatility = 0.5
)

// Band: persentil dana likuid satu bulan, nominal dan riil.
type Band struct {
	Month                     Month
	P10, P50, P90             float64
	RealP10, RealP50, RealP90 float64
}

// GoalChance: peluang tujuan tercapai tepat waktu (paling lambat TargetMonth, atau dalam
// horizon bila tanpa tanggal) dan bulan tercapai di jalur median.
type GoalChance struct {
	ID          string
	Probability float64
	P50Month    *Month // nil = di lebih dari separuh jalur tidak tercapai dalam horizon
}

// KPRChance: peluang rumah terbeli dalam horizon dan bulan pembelian di jalur median.
type KPRChance struct {
	Probability float64
	P50Month    *Month
}

type MCResult struct {
	Paths                int
	Seed                 uint64
	Volatility           float64
	Bands                []Band
	Goals                []GoalChance
	KPR                  *KPRChance
	ShortfallProbability float64 // peluang saldo pernah negatif
}

func (mc MCInput) validate() error {
	switch {
	case mc.Paths < MinPaths || mc.Paths > MaxPaths:
		return invalid("paths di luar rentang")
	case mc.Volatility < 0 || mc.Volatility > MaxVolatility:
		return invalid("volatility di luar rentang")
	}
	return mc.Input.validate()
}

// MonteCarlo menjalankan skenario yang sama di banyak jalur dengan return bulanan acak.
//
// Model: log-return bulanan berdistribusi normal dengan rata-rata yang membuat return
// tahunan yang diharapkan sama dengan AnnualReturn, dan simpangan baku Volatility/√12.
// Inflasi tetap (sama dengan proyeksi biasa). Event (KPR, pasar turun, dll.) berlaku di
// semua jalur. Generator: PCG dari math/rand/v2 dengan Seed, jadi hasilnya bisa diulang.
func MonteCarlo(mc MCInput) (MCResult, error) {
	if err := mc.validate(); err != nil {
		return MCResult{}, err
	}
	in, n, h := mc.Input, mc.Paths, mc.Input.HorizonMonths
	rng := rand.New(rand.NewPCG(mc.Seed, 0x6b697261)) // "kira"
	sigma := mc.Volatility / math.Sqrt(12)
	mu := math.Log(1+monthlyRate(in.AnnualReturn)) - sigma*sigma/2

	balances := make([][]float64, h+1) // [bulan][jalur]
	for k := range balances {
		balances[k] = make([]float64, n)
	}
	goalMonths := make([][]int, len(in.Goals)) // bulan ke-k tercapai tepat waktu, atau -1
	for i := range goalMonths {
		goalMonths[i] = make([]int, n)
	}
	kprMonths := make([]int, n)
	shortfalls := 0
	rets := make([]float64, h)
	start := in.StartMonth

	for p := range n {
		for k := range rets {
			rets[k] = math.Exp(mu+sigma*rng.NormFloat64()) - 1
		}
		r := simulate(in, rets)
		for k, pt := range r.Points {
			balances[k][p] = pt.Nominal
		}
		for i, g := range r.Goals {
			goalMonths[i][p] = -1
			if g.Month != nil && g.OnTrack {
				goalMonths[i][p] = int(*g.Month - start)
			}
		}
		kprMonths[p] = -1
		if r.KPR != nil && r.KPR.Month != nil {
			kprMonths[p] = int(*r.KPR.Month - start)
		}
		if r.FirstShortfall != nil {
			shortfalls++
		}
	}

	res := MCResult{Paths: n, Seed: mc.Seed, Volatility: mc.Volatility, Bands: make([]Band, h+1)}
	inf, index := monthlyRate(in.Inflation), 1.0
	for k, vals := range balances {
		if k > 0 {
			index *= 1 + inf
		}
		slices.Sort(vals)
		b := Band{Month: start + Month(k), P10: rank(vals, 0.1), P50: rank(vals, 0.5), P90: rank(vals, 0.9)}
		b.RealP10, b.RealP50, b.RealP90 = b.P10/index, b.P50/index, b.P90/index
		res.Bands[k] = b
	}
	for i, g := range in.Goals {
		p, med := chance(goalMonths[i], start)
		res.Goals = append(res.Goals, GoalChance{ID: g.ID, Probability: p, P50Month: med})
	}
	if res.Goals == nil {
		res.Goals = []GoalChance{}
	}
	for _, e := range in.Events {
		if e.Type == EventKPR {
			p, med := chance(kprMonths, start)
			res.KPR = &KPRChance{Probability: p, P50Month: med}
		}
	}
	res.ShortfallProbability = prob(shortfalls, n)
	roundMC(&res)
	return res, nil
}

// rank: persentil nearest-rank dari data yang sudah diurutkan.
func rank(sorted []float64, q float64) float64 {
	return sorted[int(math.Round(q*float64(len(sorted)-1)))]
}

// chance: porsi jalur yang tercapai (bulan ≥ 0) dan bulan median, dengan "tidak tercapai"
// dihitung paling akhir.
func chance(months []int, start Month) (float64, *Month) {
	sorted := slices.Clone(months)
	slices.SortFunc(sorted, func(a, b int) int {
		if a < 0 {
			a = math.MaxInt
		}
		if b < 0 {
			b = math.MaxInt
		}
		return a - b
	})
	hits := 0
	for _, m := range months {
		if m >= 0 {
			hits++
		}
	}
	var med *Month
	if m := sorted[(len(sorted)-1)/2]; m >= 0 {
		mm := start + Month(m)
		med = &mm
	}
	return prob(hits, len(months)), med
}

func prob(hits, n int) float64 { return math.Round(float64(hits)/float64(n)*1e4) / 1e4 }

func roundMC(r *MCResult) {
	for i := range r.Bands {
		b := &r.Bands[i]
		b.P10, b.P50, b.P90 = math.Round(b.P10), math.Round(b.P50), math.Round(b.P90)
		b.RealP10, b.RealP50, b.RealP90 = math.Round(b.RealP10), math.Round(b.RealP50), math.Round(b.RealP90)
	}
}
