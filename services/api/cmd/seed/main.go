// Command seed mengisi data contoh persona Raka (29, software engineer, Jakarta)
// untuk user demo (DEMO_USER_ID). Semua data ditulis lewat modul (ledger, market,
// credit), jadi invarian yang sama ikut dicek.
//
// Ledger bersifat append-only, jadi seed hanya jalan kalau user demo masih kosong.
// Untuk mengulang: `task db:reset`.
//
// Angka disusun supaya cocok dengan prototype: aset ≈ Rp 214,9 jt, utang Rp 28,5 jt,
// kekayaan bersih ≈ Rp 186,4 jt, dan amplop Belanja online jebol Rp 150 rb.
package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"kira/services/api/internal/app"
	"kira/services/api/internal/credit"
	"kira/services/api/internal/ledger"
	"kira/services/api/internal/platform"
)

func main() {
	if err := run(context.Background()); err != nil {
		slog.Error("seed gagal", "err", err)
		os.Exit(1)
	}
}

func d(s string) decimal.Decimal { return decimal.RequireFromString(s) }

func date(m time.Month, day int) time.Time { return time.Date(2026, m, day, 0, 0, 0, 0, time.UTC) }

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

	// Kurs contoh. Data asli diambil job harian dari ECB (minggu 4).
	if err := a.Market.PutRate(ctx, "USD", "IDR", date(time.December, 11), d("16250"), "seed"); err != nil {
		return err
	}

	var firstErr error
	acct := func(name string, t ledger.AccountType, sub, cur string, onBudget bool) uuid.UUID {
		if firstErr != nil {
			return uuid.Nil
		}
		id, err := L.CreateAccount(ctx, user, ledger.NewAccount{Name: name, Type: t, Subtype: sub, Currency: cur, OnBudget: onBudget})
		firstErr = err
		return id
	}
	// Aset
	bca := acct("BCA · Rekening gaji", ledger.Asset, "bank", "IDR", true)
	jago := acct("Bank Jago · Kantong", ledger.Asset, "bank", "IDR", true)
	gopay := acct("GoPay", ledger.Asset, "ewallet", "IDR", true)
	usd := acct("Tabungan USD", ledger.Asset, "bank", "USD", false)
	rdpu := acct("Reksa dana pasar uang", ledger.Asset, "money_market_fund", "IDR", false)
	emas := acct("Tabungan emas", ledger.Asset, "gold", "IDR", false)
	jht := acct("JHT BPJS Ketenagakerjaan", ledger.Asset, "jht", "IDR", false)
	// Utang
	kk := acct("Kartu kredit BCA", ledger.Liability, "credit_card", "IDR", false)
	paylater := acct("Paylater", ledger.Liability, "paylater", "IDR", false)
	kta := acct("KTA renovasi rumah orang tua", ledger.Liability, "kta", "IDR", false)
	// Pendapatan, beban, ekuitas
	gaji := acct("Gaji", ledger.Income, "salary", "IDR", false)
	kos := acct("Kos", ledger.Expense, "rent", "IDR", false)
	makan := acct("Makan", ledger.Expense, "food", "IDR", false)
	belanja := acct("Belanja online", ledger.Expense, "shopping", "IDR", false)
	ortu := acct("Kiriman orang tua", ledger.Expense, "family", "IDR", false)
	saldoAwal := acct("Saldo awal", ledger.Equity, "opening", "IDR", false)
	saldoAwalUSD := acct("Saldo awal (USD)", ledger.Equity, "opening", "USD", false)
	if firstErr != nil {
		return firstErr
	}

	post := func(key string, day time.Time, desc string, kind ledger.EntryKind, env uuid.UUID, ps ...ledger.Posting) {
		if firstErr != nil {
			return
		}
		_, firstErr = L.Post(ctx, user, ledger.NewEntry{Date: day, Description: desc, Kind: kind, Envelope: env, IdempotencyKey: "seed:" + key, Postings: ps})
	}
	p := func(acc uuid.UUID, amount string) ledger.Posting {
		return ledger.Posting{AccountID: acc, Amount: d(amount)}
	}
	opening := func(key string, acc uuid.UUID, amount string, liability bool) {
		if liability {
			post(key, date(time.October, 31), "Saldo awal", ledger.KindOpening, uuid.Nil, p(saldoAwal, amount), p(acc, "-"+amount))
			return
		}
		eq := saldoAwal
		if acc == usd {
			eq = saldoAwalUSD
		}
		post(key, date(time.October, 31), "Saldo awal", ledger.KindOpening, uuid.Nil, p(acc, amount), p(eq, "-"+amount))
	}

	opening("open:bca", bca, "15200000", false)
	opening("open:jago", jago, "35160572", false)
	opening("open:gopay", gopay, "2650000", false)
	opening("open:usd", usd, "2175", false)
	opening("open:rdpu", rdpu, "45000000", false)
	opening("open:emas", emas, "22000000", false)
	opening("open:jht", jht, "50600000", false)
	opening("open:kk", kk, "6900000", true)
	opening("open:paylater", paylater, "1800000", true)
	opening("open:kta", kta, "21200000", true)
	if firstErr != nil {
		return firstErr
	}

	// Amplop
	env := map[string]uuid.UUID{}
	for i, e := range []struct {
		name string
		kind ledger.EnvelopeKind
	}{
		{"Kos", ledger.EnvelopeSpending}, {"Makan", ledger.EnvelopeSpending}, {"Transport", ledger.EnvelopeSpending},
		{"Orang tua", ledger.EnvelopeSpending}, {"Belanja online", ledger.EnvelopeSpending},
		{"Dana darurat", ledger.EnvelopeGoal}, {"DP rumah", ledger.EnvelopeGoal}, {"Nikah", ledger.EnvelopeGoal},
	} {
		id, err := L.CreateEnvelope(ctx, user, e.name, e.kind, int32(i+1))
		if err != nil {
			return err
		}
		env[e.name] = id
	}
	unassigned, err := L.UnassignedEnvelope(ctx, user)
	if err != nil {
		return err
	}
	move := func(key, to, amount string, day time.Time) {
		if firstErr == nil {
			firstErr = L.Move(ctx, user, unassigned, env[to], d(amount), day, "seed:"+key)
		}
	}

	// Awal November: uang yang ada dibagi ke amplop.
	nov1 := date(time.November, 1)
	move("alloc:dd", "Dana darurat", "29000000", nov1)
	move("alloc:dp", "DP rumah", "12000000", nov1)
	move("alloc:nikah", "Nikah", "5000000", nov1)
	move("alloc:kos", "Kos", "2500000", nov1)
	move("alloc:ortu", "Orang tua", "2000000", nov1)
	move("alloc:makan", "Makan", "1500000", nov1)

	post("kos-nov", date(time.November, 2), "Bayar kos November", "", env["Kos"], p(kos, "2500000"), p(bca, "-2500000"))
	post("ortu-nov", date(time.November, 5), "Kirim ke orang tua", "", env["Orang tua"], p(ortu, "2000000"), p(bca, "-2000000"))
	post("makan-nov", date(time.November, 20), "Makan & GoFood November", "", env["Makan"], p(makan, "1250000"), p(gopay, "-1250000"))
	post("belanja-kk", date(time.November, 12), "Belanja online pakai kartu kredit", "", uuid.Nil, p(belanja, "1600000"), p(kk, "-1600000"))
	post("bayar-kk", date(time.November, 3), "Bayar tagihan kartu kredit", "", uuid.Nil, p(kk, "3000000"), p(bca, "-3000000"))
	post("gaji-nov", date(time.November, 25), "Gaji November", "", uuid.Nil, p(bca, "18345678"), p(gaji, "-18345678"))

	// Gajian: sebagian dibagi ke amplop.
	nov25 := date(time.November, 25)
	move("alloc:transport", "Transport", "600000", nov25)
	move("alloc:belanja", "Belanja online", "500000", nov25)
	move("alloc:dd2", "Dana darurat", "3000000", nov25)
	move("alloc:dp2", "DP rumah", "4000000", nov25)
	move("alloc:nikah2", "Nikah", "2000000", nov25)

	post("belanja-gopay", date(time.December, 6), "Belanja online", "", env["Belanja online"], p(belanja, "650000"), p(gopay, "-650000"))
	if firstErr != nil {
		return firstErr
	}

	err = a.Credit.SetTerms(ctx, user, kk, credit.Terms{Limit: d("25000000"), StatementDay: 15, DueDay: 3, MonthlyRate: decimal.NullDecimal{Decimal: d("1.75"), Valid: true}})
	if err == nil {
		err = a.Credit.SetTerms(ctx, user, paylater, credit.Terms{Limit: d("5000000"), DueDay: 10, MonthlyRate: decimal.NullDecimal{Decimal: d("2.95"), Valid: true}})
	}
	if err != nil {
		return err
	}

	nw, err := a.Reports.NetWorth(ctx, user, date(time.December, 13))
	if err != nil {
		return err
	}
	fmt.Printf("Seed Raka selesai. Aset %s · utang %s · kekayaan bersih %s · likuid %s (IDR)\n",
		nw.Assets.StringFixed(0), nw.Liabilities.StringFixed(0), nw.Net.StringFixed(0), nw.Liquid.StringFixed(0))
	return nil
}
