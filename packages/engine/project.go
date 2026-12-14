package engine

import (
	"math"
	"strconv"
)

// Input adalah satu skenario. Semua nominal dalam IDR, persen sebagai pecahan (0.06 = 6%).
type Input struct {
	StartMonth    Month         `json:"start_month"`
	HorizonMonths int           `json:"horizon_months"`
	Liquid        float64       `json:"liquid"`         // dana likuid di awal StartMonth
	MonthlySaving float64       `json:"monthly_saving"` // sisa uang per bulan setelah pengeluaran & cicilan yang berjalan
	MonthlyIncome float64       `json:"monthly_income"` // opsional; untuk rasio cicilan KPR (0 = tidak dihitung)
	AnnualReturn  float64       `json:"annual_return"`
	Inflation     float64       `json:"inflation"`
	Installments  []Installment `json:"installments"`
	Goals         []Goal        `json:"goals"`
	Events        []Event       `json:"events"`
}

// Installment yang sedang berjalan. Setelah MonthsLeft bulan, nominalnya kembali jadi tabungan.
type Installment struct {
	Name       string  `json:"name"`
	Monthly    float64 `json:"monthly"`
	MonthsLeft int     `json:"months_left"`
}

// Goal: target dalam nilai hari ini. Bila InflationLinked, target ikut naik dengan inflasi.
type Goal struct {
	ID              string  `json:"id"`
	Name            string  `json:"name"`
	Target          float64 `json:"target"`
	TargetMonth     *Month  `json:"target_month,omitempty"`
	InflationLinked bool    `json:"inflation_linked"`
}

type EventType string

const (
	EventKPR           EventType = "kpr"
	EventMarketDip     EventType = "market_dip"
	EventLumpSum       EventType = "lump_sum"
	EventMonthlyChange EventType = "monthly_change"
)

// Event mengubah jalur proyeksi. Field yang dipakai tergantung Type.
type Event struct {
	Type EventType `json:"type"`

	// kpr: beli rumah. Bila Month kosong, dibeli pada bulan pertama saldo cukup untuk
	// uang muka + biaya dan tujuan dengan ID ReserveGoal (mis. dana darurat) tetap utuh.
	Month       *Month  `json:"month,omitempty"`
	Price       float64 `json:"price,omitempty"`        // harga rumah (nilai hari ini, ikut inflasi sampai dibeli)
	DownPayment float64 `json:"down_payment,omitempty"` // pecahan harga, mis. 0.2
	Costs       float64 `json:"costs,omitempty"`        // biaya akad, pajak, dll. sebagai pecahan harga
	AnnualRate  float64 `json:"annual_rate,omitempty"`
	Years       int     `json:"years,omitempty"`
	ReserveGoal string  `json:"reserve_goal,omitempty"`

	// market_dip: saldo turun Drop (pecahan) pada Month.
	Drop float64 `json:"drop,omitempty"`

	// lump_sum: uang masuk (+) atau keluar (−) sekali pada Month, mis. biaya pernikahan.
	// monthly_change: tabungan per bulan berubah sebesar Amount mulai Month, selama Months bulan
	// (0 = sampai akhir horizon), mis. biaya rumah tangga baru atau tanggungan orang tua.
	// Amount dalam nilai hari ini dan ikut inflasi.
	Amount float64 `json:"amount,omitempty"`
	Months int     `json:"months,omitempty"`
}

type Point struct {
	Month   Month   `json:"month"`
	Nominal float64 `json:"nominal"`
	Real    float64 `json:"real"`
}

type GoalHit struct {
	ID string `json:"id"`
	// Month: bulan pertama tujuan tercapai; nil bila tidak tercapai dalam horizon.
	Month *Month `json:"month"`
	// Target pada bulan tercapai (nominal), atau pada akhir horizon bila belum tercapai.
	Target float64 `json:"target"`
	// OnTrack: tercapai paling lambat TargetMonth (true bila tujuan tidak punya tanggal tapi tercapai).
	OnTrack bool `json:"on_track"`
}

type KPRResult struct {
	Month      *Month  `json:"month"`   // nil = saldo tidak pernah cukup dalam horizon
	Price      float64 `json:"price"`   // harga saat dibeli (nominal)
	Upfront    float64 `json:"upfront"` // uang muka + biaya
	Loan       float64 `json:"loan"`
	Monthly    float64 `json:"monthly"`     // angsuran tetap per bulan
	MonthsPaid int     `json:"months_paid"` // angsuran yang jatuh dalam horizon
	// InstallmentRatio: (angsuran KPR + cicilan lain yang masih berjalan) ÷ MonthlyIncome
	// pada bulan rumah dibeli, dibulatkan 4 desimal. 0 bila MonthlyIncome tidak diisi.
	InstallmentRatio float64 `json:"installment_ratio"`
}

type Result struct {
	Points []Point    `json:"points"` // satu per bulan, termasuk StartMonth (saldo awal)
	Goals  []GoalHit  `json:"goals"`
	KPR    *KPRResult `json:"kpr,omitempty"`
	// FirstShortfall: bulan pertama saldo negatif (rencana tidak terbiayai), nil bila tidak pernah.
	FirstShortfall *Month `json:"first_shortfall"`
}

const MaxHorizon = 40 * 12

func (in Input) validate() error {
	switch {
	case in.HorizonMonths < 1 || in.HorizonMonths > MaxHorizon:
		return invalid("horizon_months harus 1.." + strconv.Itoa(MaxHorizon))
	case in.AnnualReturn <= -1 || in.AnnualReturn > 1:
		return invalid("annual_return di luar rentang")
	case in.Inflation <= -1 || in.Inflation > 1:
		return invalid("inflation di luar rentang")
	case in.MonthlyIncome < 0:
		return invalid("monthly_income tidak boleh negatif")
	}
	for _, e := range in.Events {
		switch e.Type {
		case EventKPR:
			if e.Price <= 0 || e.DownPayment < 0 || e.DownPayment >= 1 || e.Costs < 0 || e.Years < 1 || e.Years > 35 || e.AnnualRate < 0 {
				return invalid("parameter kpr tidak valid")
			}
		case EventMarketDip:
			if e.Month == nil || e.Drop <= 0 || e.Drop >= 1 {
				return invalid("market_dip butuh month dan drop 0..1")
			}
		case EventLumpSum:
			if e.Month == nil || e.Amount == 0 {
				return invalid("lump_sum butuh month dan amount bukan nol")
			}
		case EventMonthlyChange:
			if e.Month == nil || e.Amount == 0 || e.Months < 0 {
				return invalid("monthly_change butuh month, amount bukan nol, dan months ≥ 0")
			}
		default:
			return invalid("jenis event " + strconv.Quote(string(e.Type)) + " tidak dikenal")
		}
	}
	return nil
}

// Annuity: angsuran tetap per bulan untuk pinjaman `loan` dengan bunga tahunan `annualRate`
// (dibagi 12, konvensi KPR di Indonesia) selama `months` bulan.
func Annuity(loan, annualRate float64, months int) float64 {
	if months <= 0 {
		return 0
	}
	r := annualRate / 12
	if r == 0 {
		return loan / float64(months)
	}
	return loan * r / (1 - math.Pow(1+r, -float64(months)))
}

// monthlyRate mengubah laju tahunan efektif menjadi laju bulanan yang setara.
func monthlyRate(annual float64) float64 { return math.Pow(1+annual, 1.0/12) - 1 }

// Project menjalankan satu skenario.
func Project(in Input) (Result, error) {
	if err := in.validate(); err != nil {
		return Result{}, err
	}
	res := simulate(in, nil)
	round(&res)
	return res, nil
}

// simulate menjalankan satu jalur. rets berisi return per bulan (indeks 0 = bulan ke-1);
// nil = return tetap AnnualReturn (proyeksi biasa). Input harus sudah divalidasi.
func simulate(in Input, rets []float64) Result {
	ret, inf := monthlyRate(in.AnnualReturn), monthlyRate(in.Inflation)

	var kpr *Event
	dips := map[Month]float64{}
	lumps := map[Month]float64{}
	var changes []Event
	for i := range in.Events {
		switch e := &in.Events[i]; e.Type {
		case EventKPR:
			kpr = e
		case EventMarketDip:
			dips[*e.Month] = e.Drop
		case EventLumpSum:
			lumps[*e.Month] += e.Amount
		case EventMonthlyChange:
			changes = append(changes, *e)
		}
	}

	res := Result{Points: make([]Point, 0, in.HorizonMonths+1), Goals: make([]GoalHit, len(in.Goals))}
	for i, g := range in.Goals {
		res.Goals[i].ID = g.ID
	}
	var kprRes *KPRResult
	if kpr != nil {
		kprRes = &KPRResult{}
		res.KPR = kprRes
	}

	balance, index := in.Liquid, 1.0
	record := func(m Month) {
		res.Points = append(res.Points, Point{Month: m, Nominal: balance, Real: balance / index})
		if balance < 0 && res.FirstShortfall == nil {
			mm := m
			res.FirstShortfall = &mm
		}
	}
	targetAt := func(g Goal) float64 {
		if g.InflationLinked {
			return g.Target * index
		}
		return g.Target
	}
	checkGoals := func(m Month) {
		cum := 0.0
		for i, g := range in.Goals {
			cum += targetAt(g)
			hit := &res.Goals[i]
			if hit.Month == nil && balance >= cum {
				mm := m
				hit.Month, hit.Target = &mm, targetAt(g)
				hit.OnTrack = g.TargetMonth == nil || m <= *g.TargetMonth
			}
		}
	}
	reserveFor := func(id string) float64 {
		cum := 0.0
		for _, g := range in.Goals {
			cum += targetAt(g)
			if g.ID == id {
				return cum
			}
		}
		return 0
	}

	start := in.StartMonth
	record(start)
	checkGoals(start)

	kprLeft := 0
	for k := 1; k <= in.HorizonMonths; k++ {
		m := start + Month(k)
		index *= 1 + inf
		saving := in.MonthlySaving
		for _, inst := range in.Installments {
			if k > inst.MonthsLeft {
				saving += inst.Monthly // cicilan sudah lunas: nominalnya kembali jadi tabungan
			}
		}
		for _, c := range changes {
			if m >= *c.Month && (c.Months == 0 || m < *c.Month+Month(c.Months)) {
				saving += c.Amount * index
			}
		}
		if kprLeft > 0 {
			saving -= kprRes.Monthly
			kprRes.MonthsPaid++
			kprLeft--
		}
		r := ret
		if rets != nil {
			r = rets[k-1]
		}
		balance = balance*(1+r) + saving
		if d, ok := dips[m]; ok {
			balance *= 1 - d
		}
		if a, ok := lumps[m]; ok {
			balance += a * index
		}
		checkGoals(m) // sebelum uang muka KPR keluar: tujuan DP tercapai di bulan rumah dibeli

		if kpr != nil && kprRes.Month == nil {
			price := kpr.Price * index
			upfront := price * (kpr.DownPayment + kpr.Costs)
			due := kpr.Month != nil && m == *kpr.Month
			ready := kpr.Month == nil && balance >= upfront+reserveFor(kpr.ReserveGoal)
			if due || ready {
				mm := m
				loan := price * (1 - kpr.DownPayment)
				*kprRes = KPRResult{Month: &mm, Price: price, Upfront: upfront, Loan: loan, Monthly: Annuity(loan, kpr.AnnualRate, kpr.Years*12)}
				if in.MonthlyIncome > 0 {
					other := 0.0
					for _, inst := range in.Installments {
						if k < inst.MonthsLeft { // masih ada angsuran bulan depan
							other += inst.Monthly
						}
					}
					kprRes.InstallmentRatio = math.Round((kprRes.Monthly+other)/in.MonthlyIncome*1e4) / 1e4
				}
				balance -= upfront
				kprLeft = kpr.Years * 12
			}
		}
		record(m)
	}
	for i, g := range in.Goals {
		if res.Goals[i].Month == nil {
			res.Goals[i].Target = targetAt(g)
		}
	}
	return res
}

// round membulatkan semua nominal ke rupiah supaya JSON native & WASM identik dan mudah dibaca.
func round(r *Result) {
	for i := range r.Points {
		r.Points[i].Nominal = math.Round(r.Points[i].Nominal)
		r.Points[i].Real = math.Round(r.Points[i].Real)
	}
	for i := range r.Goals {
		r.Goals[i].Target = math.Round(r.Goals[i].Target)
	}
	if k := r.KPR; k != nil {
		k.Price, k.Upfront, k.Loan, k.Monthly = math.Round(k.Price), math.Round(k.Upfront), math.Round(k.Loan), math.Round(k.Monthly)
	}
}
