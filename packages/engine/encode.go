package engine

import (
	"math"
	"strconv"
)

// AppendJSON menulis Result sebagai JSON tanpa encoding/json. Dipakai native dan WASM,
// jadi keluarannya byte-identik di kedua sisi; encoding/json sengaja tidak masuk ke WASM
// karena menggandakan ukuran file (lihat docs/adr/0004-engine-wasm.md).
func (r Result) AppendJSON(b []byte) []byte {
	b = append(b, `{"points":[`...)
	for i, p := range r.Points {
		if i > 0 {
			b = append(b, ',')
		}
		b = append(b, `{"month":`...)
		b = appendMonth(b, p.Month)
		b = append(b, `,"nominal":`...)
		b = appendNum(b, p.Nominal)
		b = append(b, `,"real":`...)
		b = appendNum(b, p.Real)
		b = append(b, '}')
	}
	b = append(b, `],"goals":[`...)
	for i, g := range r.Goals {
		if i > 0 {
			b = append(b, ',')
		}
		b = append(b, `{"id":`...)
		b = strconv.AppendQuote(b, g.ID)
		b = append(b, `,"month":`...)
		b = appendMonthPtr(b, g.Month)
		b = append(b, `,"target":`...)
		b = appendNum(b, g.Target)
		b = append(b, `,"on_track":`...)
		b = strconv.AppendBool(b, g.OnTrack)
		b = append(b, '}')
	}
	b = append(b, ']')
	if k := r.KPR; k != nil {
		b = append(b, `,"kpr":{"month":`...)
		b = appendMonthPtr(b, k.Month)
		for _, f := range [...]struct {
			name string
			v    float64
		}{{"price", k.Price}, {"upfront", k.Upfront}, {"loan", k.Loan}, {"monthly", k.Monthly}} {
			b = append(b, `,"`...)
			b = append(b, f.name...)
			b = append(b, `":`...)
			b = appendNum(b, f.v)
		}
		b = append(b, `,"months_paid":`...)
		b = strconv.AppendInt(b, int64(k.MonthsPaid), 10)
		b = append(b, `,"installment_ratio":`...)
		b = appendNum(b, k.InstallmentRatio)
		b = append(b, '}')
	}
	b = append(b, `,"first_shortfall":`...)
	b = appendMonthPtr(b, r.FirstShortfall)
	return append(b, '}')
}

func appendMonth(b []byte, m Month) []byte { return append(append(append(b, '"'), m.String()...), '"') }

func appendMonthPtr(b []byte, m *Month) []byte {
	if m == nil {
		return append(b, "null"...)
	}
	return appendMonth(b, *m)
}

// appendNum menulis angka seperti encoding/json: notasi biasa, tanpa eksponen untuk nominal rupiah.
func appendNum(b []byte, v float64) []byte {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return append(b, '0')
	}
	return strconv.AppendFloat(b, v, 'f', -1, 64)
}

// AppendJSON menulis MCResult sebagai JSON (lihat Result.AppendJSON).
func (r MCResult) AppendJSON(b []byte) []byte {
	b = append(b, `{"paths":`...)
	b = strconv.AppendInt(b, int64(r.Paths), 10)
	b = append(b, `,"seed":`...)
	b = strconv.AppendUint(b, r.Seed, 10)
	b = append(b, `,"volatility":`...)
	b = appendNum(b, r.Volatility)
	b = append(b, `,"bands":[`...)
	for i, band := range r.Bands {
		if i > 0 {
			b = append(b, ',')
		}
		b = append(b, `{"month":`...)
		b = appendMonth(b, band.Month)
		for _, f := range [...]struct {
			name string
			v    float64
		}{{"p10", band.P10}, {"p50", band.P50}, {"p90", band.P90}, {"real_p10", band.RealP10}, {"real_p50", band.RealP50}, {"real_p90", band.RealP90}} {
			b = append(b, `,"`...)
			b = append(b, f.name...)
			b = append(b, `":`...)
			b = appendNum(b, f.v)
		}
		b = append(b, '}')
	}
	b = append(b, `],"goals":[`...)
	for i, g := range r.Goals {
		if i > 0 {
			b = append(b, ',')
		}
		b = append(b, `{"id":`...)
		b = strconv.AppendQuote(b, g.ID)
		b = append(b, `,"probability":`...)
		b = appendNum(b, g.Probability)
		b = append(b, `,"p50_month":`...)
		b = appendMonthPtr(b, g.P50Month)
		b = append(b, '}')
	}
	b = append(b, ']')
	if k := r.KPR; k != nil {
		b = append(b, `,"kpr":{"probability":`...)
		b = appendNum(b, k.Probability)
		b = append(b, `,"p50_month":`...)
		b = appendMonthPtr(b, k.P50Month)
		b = append(b, '}')
	}
	b = append(b, `,"shortfall_probability":`...)
	b = appendNum(b, r.ShortfallProbability)
	return append(b, '}')
}
