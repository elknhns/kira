// Command seed mengisi data contoh persona Raka (29, software engineer, Jakarta)
// untuk user demo (DEMO_USER_ID): 12 bulan riwayat, dari saldo awal 31 Des 2025
// sampai 13 Des 2026. Semua data ditulis lewat modul (ledger, market, credit),
// jadi invarian yang sama ikut dicek.
//
// Cara kerja:
//  1. Susun rencana transaksi bulanan (gaji, kos, cicilan, investasi, THR, dst).
//  2. Saldo awal tiap akun = saldo target hari ini − total arus di rencana, supaya
//     angka akhirnya tetap cocok dengan prototype (aset Rp 214,9 jt, utang Rp 28,5 jt).
//  3. Simulasikan saldo per langkah; seed menolak jalan kalau ada saldo yang sempat negatif.
//  4. Tulis semuanya, lalu cek saldo akhir sama persis dengan target.
//
// Ledger bersifat append-only, jadi seed hanya jalan kalau user demo masih kosong.
// Untuk mengulang: `task db:reset`.
package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"sort"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"kira/services/api/internal/app"
	"kira/services/api/internal/budget"
	"kira/services/api/internal/credit"
	"kira/services/api/internal/ledger"
	"kira/services/api/internal/market"
	"kira/services/api/internal/platform"
)

func main() {
	if err := run(context.Background()); err != nil {
		slog.Error("seed gagal", "err", err)
		os.Exit(1)
	}
}

func d(s string) decimal.Decimal { return decimal.RequireFromString(s) }

func day(y int, m time.Month, dd int) time.Time { return time.Date(y, m, dd, 0, 0, 0, 0, time.UTC) }

var (
	openingDate = day(2025, time.December, 31)
	today       = day(2026, time.December, 13)
	salary      = d("18345678")
)

type acctDef struct {
	key, name, subtype, currency string
	typ                          ledger.AccountType
	onBudget                     bool
	target                       string // saldo natural hari ini; "" = tidak dicek (pendapatan/beban/ekuitas)
}

var accounts = []acctDef{
	{"bca", "BCA · Rekening gaji", "bank", "IDR", ledger.Asset, true, "26045678"},
	{"jago", "Bank Jago · Kantong", "bank", "IDR", ledger.Asset, true, "35160572"},
	{"gopay", "GoPay", "ewallet", "IDR", ledger.Asset, true, "750000"},
	{"usd", "Tabungan USD", "bank", "USD", ledger.Asset, false, "2175"},
	{"rdpu", "Reksa dana pasar uang", "money_market_fund", "IDR", ledger.Asset, false, "45000000"},
	{"emas", "Tabungan emas", "gold", "IDR", ledger.Asset, false, "22000000"},
	{"jht", "JHT BPJS Ketenagakerjaan", "jht", "IDR", ledger.Asset, false, "50600000"},
	{"kk", "Kartu kredit BCA", "credit_card", "IDR", ledger.Liability, false, "5500000"},
	{"paylater", "Paylater", "paylater", "IDR", ledger.Liability, false, "1800000"},
	{"kta", "KTA renovasi rumah orang tua", "kta", "IDR", ledger.Liability, false, "21200000"},
	{"gaji", "Gaji", "salary", "IDR", ledger.Income, false, ""},
	{"thr", "THR", "thr", "IDR", ledger.Income, false, ""},
	{"naik", "Kenaikan nilai aset", "valuation", "IDR", ledger.Income, false, ""},
	{"kos", "Kos", "rent", "IDR", ledger.Expense, false, ""},
	{"makan", "Makan", "food", "IDR", ledger.Expense, false, ""},
	{"transport", "Transport", "transport", "IDR", ledger.Expense, false, ""},
	{"belanja", "Belanja online", "shopping", "IDR", ledger.Expense, false, ""},
	{"ortu", "Kiriman orang tua", "family", "IDR", ledger.Expense, false, ""},
	{"hiburan", "Langganan & hiburan", "entertainment", "IDR", ledger.Expense, false, ""},
	{"elektronik", "Elektronik", "electronics", "IDR", ledger.Expense, false, ""},
	{"liburan", "Liburan & mudik", "travel", "IDR", ledger.Expense, false, ""},
	{"bunga", "Bunga & biaya", "interest", "IDR", ledger.Expense, false, ""},
	{"modal", "Saldo awal", "opening", "IDR", ledger.Equity, false, ""},
	{"modalUSD", "Saldo awal (USD)", "opening", "USD", ledger.Equity, false, ""},
}

var envelopes = []struct {
	name string
	kind ledger.EnvelopeKind
}{
	{"Kos", ledger.EnvelopeSpending}, {"Makan", ledger.EnvelopeSpending}, {"Transport", ledger.EnvelopeSpending},
	{"Orang tua", ledger.EnvelopeSpending}, {"Belanja online", ledger.EnvelopeSpending},
	{"Cicilan", ledger.EnvelopeSpending}, {"Tagihan kartu kredit", ledger.EnvelopeSpending},
	{"Investasi", ledger.EnvelopeSpending}, {"Liburan & mudik", ledger.EnvelopeSpending},
	{"Dana darurat", ledger.EnvelopeGoal}, {"DP rumah", ledger.EnvelopeGoal}, {"Nikah", ledger.EnvelopeGoal},
}

// Kurs USD/IDR hari kerja terakhir tiap bulan: kurs referensi ECB, dihitung silang
// (IDR per EUR ÷ USD per EUR, 6 desimal). Setelah seed, job harian (/internal/jobs/fx)
// menambah kurs terbaru dengan cara hitung yang sama.
var rates = []struct {
	date time.Time
	rate string
}{
	{day(2025, 12, 31), "16715.600000"}, {day(2026, 1, 30), "16788.321168"}, {day(2026, 2, 27), "16801.101228"},
	{day(2026, 3, 31), "16964.898243"}, {day(2026, 4, 30), "17345.701589"}, {day(2026, 5, 29), "17816.248712"},
	{day(2026, 6, 30), "17903.203440"}, {day(2026, 7, 31), "18052.398781"}, {day(2026, 8, 31), "17710.003449"},
	{day(2026, 9, 30), "17891.096433"}, {day(2026, 10, 30), "18148.200859"}, {day(2026, 11, 30), "18394.299614"},
	{day(2026, 12, 11), "18390.896488"},
}

// BI-Rate yang pernah diumumkan (tanggal = tanggal siaran pers RDG). Perbarui dengan
// `task bi-rate:set` setelah RDG berikutnya.
var biRates = []struct {
	date      time.Time
	pct, link string
}{
	{day(2026, 7, 22), "5.75", "https://www.bi.go.id/id/iru/highlight-news/Pages/BI-Rate-Tetap-5,75-Memperkuat-Stabilitas,-Mendorong-Pertumbuhan-Ekonomi.aspx"},
	{day(2026, 11, 18), "6.00", "https://www.bi.go.id/id/publikasi/ruang-media/news-release/Pages/sp_2825426.aspx"},
}

type leg struct {
	acc string
	amt decimal.Decimal // + debit, − kredit
}

// step adalah satu langkah rencana: jurnal (legs), pindah amplop (moveTo), jurnal balik
// (reverse), atau menjalankan aturan gajian untuk jurnal gaji (runRule).
type step struct {
	seq     int
	date    time.Time
	key     string
	desc    string
	kind    ledger.EntryKind
	env     string // amplop sumber untuk uang keluar dari akun on-budget
	legs    []leg
	moveTo  string // pindah dana dari Belum dialokasikan ke amplop ini
	amount  decimal.Decimal
	reverse string // key jurnal yang dibalik
	runRule string // key jurnal gaji yang dibagi aturan "Gajian"
}

type plan struct{ steps []step }

func (p *plan) add(s step) { s.seq = len(p.steps); p.steps = append(p.steps, s) }

// pay: uang keluar dari akun `from` ke akun `to` (beban atau akun lain).
func (p *plan) pay(date time.Time, key, desc, env, to, from string, amount decimal.Decimal) {
	p.add(step{date: date, key: key, desc: desc, env: env, legs: []leg{{to, amount}, {from, amount.Neg()}}})
}

func (p *plan) move(date time.Time, key, to string, amount decimal.Decimal) {
	if amount.IsPositive() {
		p.add(step{date: date, key: key, moveTo: to, amount: amount})
	}
}

func (p *plan) valuation(date time.Time, key, desc, acc string, amount decimal.Decimal) {
	p.add(step{date: date, key: key, desc: desc, kind: ledger.KindValuation, legs: []leg{{acc, amount}, {"naik", amount.Neg()}}})
}

// splitGoals membagi saldo awal ke amplop tujuan (dibulatkan ke ribuan; sisa pecahan tetap di Belum dialokasikan).
func (p *plan) splitGoals(date time.Time, key string, rest decimal.Decimal, dd, dp, nikah string) {
	k := decimal.NewFromInt(1000)
	part := func(pct string) decimal.Decimal { return rest.Mul(d(pct)).Div(k).Floor().Mul(k) }
	p.move(date, key+":dd", "Dana darurat", part(dd))
	p.move(date, key+":dp", "DP rumah", part(dp))
	p.move(date, key+":nikah", "Nikah", part(nikah))
}

type bill struct {
	env string
	amt decimal.Decimal
}

var (
	kkRegular = d("900000")
	laptop    = d("500000")
)

// kkPayment: tagihan kartu kredit bulan m = belanja rutin bulan lalu (+ cicilan laptop mulai September).
func kkPayment(m time.Month) decimal.Decimal {
	if m >= time.September {
		return kkRegular.Add(laptop)
	}
	return kkRegular
}

// bills: amplop yang harus terisi sebelum bulan m dimulai.
func bills(m time.Month) []bill {
	cicilan := d("2290000") // KTA
	if m >= time.November {
		cicilan = d("2740000") // + paylater kulkas
	}
	return []bill{
		{"Kos", d("2500000")}, {"Orang tua", d("2000000")}, {"Makan", d("1250000")}, {"Transport", d("600000")},
		{"Belanja online", d("500000")}, {"Cicilan", cicilan}, {"Tagihan kartu kredit", kkPayment(m)},
	}
}

func buildPlan() plan {
	var p plan
	topup := func(m time.Month) decimal.Decimal {
		switch m {
		case time.November:
			return d("2800000")
		case time.December:
			return d("2000000")
		}
		return d("2350000")
	}

	for m := time.January; m <= time.December; m++ {
		at := func(dd int) time.Time { return day(2026, m, dd) }
		past := func(dd int) bool { return !at(dd).After(today) }
		mk := func(s string) string { return fmt.Sprintf("%s-%02d", s, int(m)) }

		if past(1) {
			p.pay(at(1), mk("topup"), "Top up GoPay", "", "gopay", "bca", topup(m))
		}
		if past(2) {
			p.pay(at(2), mk("kos"), "Bayar kos", "Kos", "kos", "bca", d("2500000"))
		}
		if past(3) {
			p.pay(at(3), mk("bayar-kk"), "Bayar tagihan kartu kredit", "Tagihan kartu kredit", "kk", "bca", kkPayment(m))
		}
		if past(5) {
			p.pay(at(5), mk("ortu"), "Kirim ke orang tua", "Orang tua", "ortu", "bca", d("2000000"))
		}
		if past(8) {
			p.pay(at(8), mk("transport"), "KRL, ojol & bensin", "Transport", "transport", "gopay", d("600000"))
		}
		if past(10) {
			p.add(step{date: at(10), key: mk("kta"), desc: "Cicilan KTA", env: "Cicilan",
				legs: []leg{{"kta", d("2120000")}, {"bunga", d("170000")}, {"bca", d("-2290000")}}})
			if m >= time.November {
				p.pay(at(10), mk("paylater"), "Cicilan paylater (kulkas)", "Cicilan", "paylater", "gopay", d("450000"))
			}
		}
		if m == time.December {
			// Desember berjalan: belanja online lebih besar dari amplopnya (jebol Rp 150 rb) dan tiket konser di kartu kredit.
			p.pay(at(6), "belanja-12", "Belanja online", "Belanja online", "belanja", "gopay", d("650000"))
			p.pay(at(9), "konser-12", "Tiket konser", "", "hiburan", "kk", d("1500000"))
			continue
		}
		p.pay(at(12), mk("belanja"), "Belanja online", "Belanja online", "belanja", "gopay", d("500000"))
		p.pay(at(14), mk("langganan"), "Langganan, makan di luar & nonton", "", "hiburan", "kk", kkRegular)
		p.pay(at(20), mk("makan"), "Makan & GoFood", "Makan", "makan", "gopay", d("1250000"))

		// Gajian tanggal 25 dibagi aturan "Gajian" (lihat payRule): budget tagihan bulan depan,
		// investasi bulan ini, lalu sisanya ke tujuan.
		p.add(step{date: at(25), key: mk("gaji"), desc: "Gaji", legs: []leg{{"bca", salary}, {"gaji", salary.Neg()}}})
		p.add(step{date: at(25), key: mk("rule"), runRule: mk("gaji")})
		p.pay(at(26), mk("ke-jago"), "Tabung ke Bank Jago", "", "jago", "bca", d("7000000"))
		p.pay(at(27), mk("rdpu"), "Top up reksa dana pasar uang", "Investasi", "rdpu", "jago", d("3000000"))
		p.pay(at(27), mk("emas"), "Beli emas", "Investasi", "emas", "jago", d("1000000"))

		// Revaluasi akhir bulan (bukan arus kas): imbal hasil RDPU, harga emas, iuran JHT.
		end := at(1).AddDate(0, 1, -1)
		p.valuation(end, mk("val-rdpu"), "Imbal hasil reksa dana", "rdpu", d("150000"))
		p.valuation(end, mk("val-emas"), "Kenaikan harga emas", "emas", d("250000"))
		p.valuation(end, mk("val-jht"), "Iuran & hasil pengembangan JHT", "jht", d("1045000"))
	}

	// Kejadian sekali-sekali.
	p.add(step{date: day(2026, 3, 20), key: "thr", desc: "THR Lebaran", legs: []leg{{"bca", salary}, {"thr", salary.Neg()}}})
	p.move(day(2026, 3, 20), "alloc:thr-liburan", "Liburan & mudik", d("14000000"))
	p.move(day(2026, 3, 20), "alloc:thr-dp", "DP rumah", d("4345000"))
	p.pay(day(2026, 3, 28), "mudik", "Mudik Lebaran", "Liburan & mudik", "liburan", "bca", d("6000000"))
	p.pay(day(2026, 7, 15), "liburan", "Liburan ke Labuan Bajo", "Liburan & mudik", "liburan", "bca", d("8000000"))
	p.pay(day(2026, 8, 20), "laptop", "Laptop baru (cicilan 0% 12 bulan)", "", "elektronik", "kk", d("6000000"))
	p.pay(day(2026, 10, 15), "kulkas", "Kulkas untuk orang tua (paylater 6 bulan)", "", "ortu", "paylater", d("2700000"))
	p.pay(day(2026, 11, 18), "salah-input", "Belanja online", "Belanja online", "belanja", "gopay", d("300000"))
	p.add(step{date: day(2026, 11, 18), key: "koreksi", reverse: "salah-input"})

	sort.SliceStable(p.steps, func(i, j int) bool {
		if !p.steps[i].date.Equal(p.steps[j].date) {
			return p.steps[i].date.Before(p.steps[j].date)
		}
		return p.steps[i].seq < p.steps[j].seq
	})
	return p
}

// openings menghitung saldo awal (mentah) tiap akun aset & utang = target − arus rencana,
// lalu memastikan tidak ada saldo yang sempat negatif.
func openings(p plan) (map[string]decimal.Decimal, error) {
	defs := map[string]acctDef{}
	for _, a := range accounts {
		defs[a.key] = a
	}
	byKey := map[string]step{}
	legsOf := func(s step) []leg {
		if s.reverse == "" {
			return s.legs
		}
		var out []leg
		for _, l := range byKey[s.reverse].legs {
			out = append(out, leg{l.acc, l.amt.Neg()})
		}
		return out
	}
	flows := map[string]decimal.Decimal{}
	for _, s := range p.steps {
		byKey[s.key] = s
		for _, l := range legsOf(s) {
			flows[l.acc] = flows[l.acc].Add(l.amt)
		}
	}
	open := map[string]decimal.Decimal{}
	running := map[string]decimal.Decimal{}
	for _, a := range accounts {
		if a.target == "" {
			continue
		}
		raw := d(a.target)
		if a.typ == ledger.Liability {
			raw = raw.Neg()
		}
		open[a.key] = raw.Sub(flows[a.key])
		running[a.key] = open[a.key]
	}
	for acc, amt := range open {
		if (defs[acc].typ == ledger.Asset && amt.IsNegative()) || (defs[acc].typ == ledger.Liability && amt.IsPositive()) {
			return nil, fmt.Errorf("saldo awal %s tidak masuk akal: %s", acc, amt)
		}
	}
	for _, s := range p.steps {
		for _, l := range legsOf(s) {
			if _, ok := running[l.acc]; !ok {
				continue
			}
			running[l.acc] = running[l.acc].Add(l.amt)
			nat := running[l.acc]
			if defs[l.acc].typ == ledger.Liability {
				nat = nat.Neg()
			}
			if nat.IsNegative() {
				return nil, fmt.Errorf("saldo %s negatif (%s) pada %s setelah %q", l.acc, nat, s.date.Format(time.DateOnly), s.key)
			}
		}
	}
	return open, nil
}

func run(ctx context.Context) error {
	cfg, err := platform.LoadConfig()
	if err != nil {
		return err
	}
	a, err := app.New(ctx, cfg)
	if err != nil {
		return err
	}
	defer a.DB.Close()
	user, L := cfg.DemoUserID, a.Ledger

	existing, err := L.Accounts(ctx, user)
	if err != nil {
		return err
	}
	if len(existing) > 0 {
		fmt.Println("User demo sudah berisi data; seed dilewati. Jalankan `task db:reset` untuk mengulang.")
		return nil
	}

	p := buildPlan()
	open, err := openings(p)
	if err != nil {
		return err
	}

	for _, r := range rates {
		if err := a.Market.PutRate(ctx, "USD", "IDR", r.date, d(r.rate), market.ECBSource); err != nil {
			return err
		}
	}
	for _, r := range biRates {
		if err := a.Market.PutPolicyRate(ctx, market.BIRate, r.date, d(r.pct), r.link); err != nil {
			return err
		}
	}

	ids := map[string]uuid.UUID{}
	for _, def := range accounts {
		id, err := L.CreateAccount(ctx, user, ledger.NewAccount{Name: def.name, Type: def.typ, Subtype: def.subtype, Currency: def.currency, OnBudget: def.onBudget})
		if err != nil {
			return fmt.Errorf("akun %s: %w", def.key, err)
		}
		ids[def.key] = id
	}
	envIDs := map[string]uuid.UUID{}
	for i, e := range envelopes {
		id, err := L.CreateEnvelope(ctx, user, e.name, e.kind, int32(i+1))
		if err != nil {
			return err
		}
		envIDs[e.name] = id
	}
	unassigned, err := L.UnassignedEnvelope(ctx, user)
	if err != nil {
		return err
	}

	// Budget bulanan amplop tagihan (Jan 2026 – Jan 2027) dan aturan gajian yang membaginya.
	B := a.Budget
	for m := 1; m <= 13; m++ {
		month := day(2026, time.January, 1).AddDate(0, m-1, 0)
		for _, b := range bills(time.Month(min(m, 12))) {
			if err := B.SetBudget(ctx, user, envIDs[b.env], month, b.amt); err != nil {
				return fmt.Errorf("budget %s %s: %w", b.env, month.Format("2006-01"), err)
			}
		}
	}
	rule, err := B.CreateRule(ctx, user, "Gajian", ids["gaji"], []budget.Action{
		{Type: budget.FundBudgets, MonthOffset: 1},
		{Type: budget.AllocateFixed, Envelope: envIDs["Investasi"], Amount: d("4000000")},
		{Type: budget.AllocateRestPct, Envelope: envIDs["Dana darurat"], Pct: d("40")},
		{Type: budget.AllocateRestPct, Envelope: envIDs["DP rumah"], Pct: d("40")},
		{Type: budget.AllocateRestPct, Envelope: envIDs["Nikah"], Pct: d("20")},
	})
	if err != nil {
		return err
	}

	// Saldo awal 31 Des 2025.
	onBudgetOpening := decimal.Zero
	for _, def := range accounts {
		amt, ok := open[def.key]
		if !ok || amt.IsZero() {
			continue
		}
		eq := "modal"
		if def.currency == "USD" {
			eq = "modalUSD"
		}
		if def.onBudget {
			onBudgetOpening = onBudgetOpening.Add(amt)
		}
		_, err := L.Post(ctx, user, ledger.NewEntry{
			Date: openingDate, Description: "Saldo awal", Kind: ledger.KindOpening, IdempotencyKey: "seed:open:" + def.key,
			Postings: []ledger.Posting{{AccountID: ids[def.key], Amount: amt}, {AccountID: ids[eq], Amount: amt.Neg()}},
		})
		if err != nil {
			return fmt.Errorf("saldo awal %s: %w", def.key, err)
		}
	}

	// 1 Januari: saldo on-budget dibagi ke amplop tagihan Januari, sisanya ke tujuan.
	var pre plan
	jan1 := day(2026, 1, 1)
	rest := onBudgetOpening
	for _, b := range bills(time.January) {
		pre.move(jan1, "alloc-01:"+b.env, b.env, b.amt)
		rest = rest.Sub(b.amt)
	}
	pre.splitGoals(jan1, "alloc-01", rest, "0.5", "0.35", "0.15")

	entryIDs := map[string]uuid.UUID{}
	for _, s := range append(pre.steps, p.steps...) {
		key := "seed:" + s.key
		switch {
		case s.moveTo != "":
			err = L.Move(ctx, user, unassigned, envIDs[s.moveTo], s.amount, s.date, key)
		case s.reverse != "":
			_, err = L.Reverse(ctx, user, entryIDs[s.reverse], s.date, key)
		case s.runRule != "":
			_, err = B.Run(ctx, user, rule, entryIDs[s.runRule])
		default:
			ps := make([]ledger.Posting, len(s.legs))
			for i, l := range s.legs {
				ps[i] = ledger.Posting{AccountID: ids[l.acc], Amount: l.amt}
			}
			var env uuid.UUID
			if s.env != "" {
				env = envIDs[s.env]
			}
			entryIDs[s.key], err = L.Post(ctx, user, ledger.NewEntry{Date: s.date, Description: s.desc, Kind: s.kind, Envelope: env, IdempotencyKey: key, Postings: ps})
		}
		if err != nil {
			return fmt.Errorf("langkah %s (%s): %w", s.key, s.date.Format(time.DateOnly), err)
		}
	}

	// Syarat kredit & cicilan aktif (total Rp 3,24 jt/bulan → rasio cicilan ±18%).
	C := a.Credit
	if err := C.SetTerms(ctx, user, ids["kk"], credit.Terms{Limit: d("25000000"), StatementDay: 15, DueDay: 3, MonthlyRate: decimal.NullDecimal{Decimal: d("1.75"), Valid: true}}); err != nil {
		return err
	}
	if err := C.SetTerms(ctx, user, ids["paylater"], credit.Terms{Limit: d("5000000"), DueDay: 10, MonthlyRate: decimal.NullDecimal{Decimal: d("2.95"), Valid: true}}); err != nil {
		return err
	}
	for _, i := range []credit.NewInstallment{
		{AccountID: ids["kta"], Description: "KTA renovasi rumah orang tua", Principal: d("50880000"), Monthly: d("2290000"), TenorMonths: 24, StartMonth: day(2025, 11, 1)},
		{AccountID: ids["kk"], Description: "Laptop 0%", Principal: d("6000000"), Monthly: d("500000"), TenorMonths: 12, StartMonth: day(2026, 9, 1)},
		{AccountID: ids["paylater"], Description: "Kulkas untuk orang tua", Principal: d("2700000"), Monthly: d("450000"), TenorMonths: 6, StartMonth: day(2026, 11, 1)},
	} {
		if _, err := C.AddInstallment(ctx, user, i); err != nil {
			return err
		}
	}

	// Tujuan, urut prioritas: DP rumah baru dianggap siap kalau dana darurat tetap utuh.
	for i, g := range []struct {
		envelope, target string
		date             *time.Time
	}{
		{"Dana darurat", "60000000", ptr(day(2027, 6, 30))},
		{"DP rumah", "250000000", ptr(day(2030, 12, 31))},
		{"Nikah", "150000000", ptr(day(2029, 6, 30))},
	} {
		if err := a.Goals.Set(ctx, user, envIDs[g.envelope], d(g.target), g.date, int16(i+1)); err != nil {
			return err
		}
	}

	// Cek akhir: saldo hari ini harus sama persis dengan target.
	accs, err := L.Accounts(ctx, user, ledger.Asset, ledger.Liability)
	if err != nil {
		return err
	}
	for _, acc := range accs {
		for _, def := range accounts {
			if ids[def.key] == acc.ID && !acc.Balance.Equal(d(def.target)) {
				return fmt.Errorf("saldo akhir %s = %s, target %s", def.key, acc.Balance, def.target)
			}
		}
	}
	nw, err := a.Reports.NetWorth(ctx, user, today)
	if err != nil {
		return err
	}
	fmt.Printf("Seed Raka selesai (%d langkah). Aset %s · utang %s · kekayaan bersih %s · likuid %s (IDR)\n",
		len(p.steps), nw.Assets.StringFixed(0), nw.Liabilities.StringFixed(0), nw.Net.StringFixed(0), nw.Liquid.StringFixed(0))
	return nil
}

func ptr[T any](v T) *T { return &v }
