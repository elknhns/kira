package privacy_test

import (
	"context"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"kira/services/api/internal/aiquota"
	"kira/services/api/internal/app"
	"kira/services/api/internal/ledger"
	"kira/services/api/internal/platform"
	"kira/services/api/internal/privacy"
	"kira/services/api/internal/profile"
)

func newApp(t *testing.T) *app.App {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL tidak diisi")
	}
	a, err := app.New(context.Background(), platform.Config{DatabaseURL: url, DemoUserID: uuid.New()})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(a.DB.Close)
	return a
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

// seedUser mengisi setiap schema yang bisa memuat data user lewat modulnya (atau SQL untuk
// tabel yang belum punya penulis di beta), supaya purge diuji terhadap data yang realistis.
func seedUser(t *testing.T, a *app.App, user uuid.UUID, email string) {
	t.Helper()
	ctx := context.Background()
	db := a.DB
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := db.Exec(ctx, sql, args...); err != nil {
			t.Fatalf("%s: %v", sql, err)
		}
	}
	exec(`INSERT INTO auth."user" (id, name, email, "emailVerified") VALUES ($1, 'Uji', $2, true)`, user, email)
	exec(`INSERT INTO auth.account ("accountId", "providerId", "userId", password, "updatedAt")
	      VALUES ($1, 'credential', $2, 'hash-rahasia', now())`, user.String(), user)
	exec(`INSERT INTO auth.session ("expiresAt", token, "updatedAt", "userId") VALUES (now() + interval '1 day', $1, now(), $2)`,
		"tok-"+user.String(), user)
	exec(`INSERT INTO auth.verification (identifier, value, "expiresAt") VALUES ($1, 'kode', now() + interval '1 hour')`, email)
	code := "T-" + strings.ToUpper(user.String()[:8])
	exec(`INSERT INTO auth.invite (code, used_at, used_email, used_by) VALUES ($1, now(), $2, $3)`, code, email, user)

	must(t, a.Profile.Onboard(ctx, user, profile.Onboarding{
		Locale: "id", PaydayDay: 25, Income: decimal.RequireFromString("10000000"),
		Account: profile.FirstAccount{Name: "BCA", Subtype: "bank", Balance: decimal.RequireFromString("5000000"), OnBudget: true},
		Envelopes: []profile.EnvelopePlan{
			{Name: "Makan", Kind: ledger.EnvelopeSpending, Monthly: ptr(decimal.RequireFromString("3000000"))},
			{Name: "Dana darurat", Kind: ledger.EnvelopeGoal, Pct: ptr(decimal.RequireFromString("20"))},
		},
	}))

	accs, err := a.Ledger.Accounts(ctx, user, ledger.Asset)
	must(t, err)
	bank := accs[0].ID
	rules, err := a.Budget.Rules(ctx, user)
	must(t, err)
	entry, err := a.Ledger.Record(ctx, user, ledger.Txn{
		Kind: ledger.TxnIncome, Date: time.Date(2026, 11, 25, 0, 0, 0, 0, time.UTC), Amount: decimal.RequireFromString("10000000"),
		Account: bank, Category: rules[0].IncomeAccount, IdempotencyKey: "gaji-nov",
	})
	must(t, err)
	_, err = a.Budget.Run(ctx, user, rules[0].ID, entry)
	must(t, err)
	snack, err := a.Ledger.CreateCategory(ctx, user, "Jajan", ledger.Expense, "food")
	must(t, err)
	wrong, err := a.Ledger.Record(ctx, user, ledger.Txn{
		Kind: ledger.TxnExpense, Date: time.Date(2026, 11, 26, 0, 0, 0, 0, time.UTC), Amount: decimal.RequireFromString("25000"),
		Account: bank, Category: snack, IdempotencyKey: "salah-catat",
	})
	must(t, err)
	_, err = a.Ledger.Reverse(ctx, user, wrong, time.Date(2026, 11, 26, 0, 0, 0, 0, time.UTC), "koreksi") // reverses_id ikut terhapus
	must(t, err)

	card, err := a.Ledger.CreateAccount(ctx, user, ledger.NewAccount{Name: "Kartu", Type: ledger.Liability, Subtype: "credit_card", Currency: "IDR"})
	must(t, err)
	exec(`INSERT INTO credit.credit_terms (account_id, credit_limit, due_day) VALUES ($1, 20000000, 5)`, card)
	exec(`INSERT INTO credit.installments (account_id, description, principal, monthly_amount, tenor_months, start_month)
	      VALUES ($1, 'HP', 6000000, 500000, 12, '2026-11-01')`, card)
	exec(`INSERT INTO importer.csv_profiles (user_id, account_id, mapping) VALUES ($1, $2, '{"date_col":0}')`, user, bank)
	exec(`INSERT INTO goals.goals (envelope_id, target_amount, priority)
	      SELECT id, 30000000, 1 FROM ledger.envelopes WHERE user_id = $1 AND kind = 'goal' LIMIT 1`, user)
	exec(`INSERT INTO auth.passkey (name, "publicKey", "userId", "credentialID", counter, "deviceType", "backedUp")
	      VALUES ('Laptop', 'pk', $1, $2, 0, 'singleDevice', false)`, user, "cred-"+user.String())
	exec(`INSERT INTO sim.scenarios (user_id, name, params, events) VALUES ($1, 'KPR', '{}', '[]')`, user)
	exec(`INSERT INTO api.idempotency_keys (user_id, key, request_hash, response, status_code) VALUES ($1, 'k', 'h', '{}', 201)`, user)

	day := time.Date(2026, 12, 17, 0, 0, 0, 0, time.UTC)
	quota := aiquota.New(db, aiquota.Limits{PerClientDaily: 100, PerUserDaily: 100, UserMonthlyBudget: decimal.NewFromInt(1000), TotalDaily: 100000, MonthlyBudget: decimal.NewFromInt(1000000)})
	_, err = quota.Take(ctx, user, "client-uji", day)
	must(t, err)
	must(t, quota.Record(ctx, user, "client-uji", day, aiquota.Usage{TokensIn: 10, TokensOut: 20, CostUSD: decimal.RequireFromString("0.01")}))
}

func ptr[T any](v T) *T { return &v }

// rowsOf menghitung baris milik user di SETIAP tabel yang punya kolom pemilik, ditemukan dari
// katalog (bukan daftar tulisan tangan), ditambah tabel anak yang pemiliknya lewat FK.
// Tabel baru dengan user_id yang lupa ditambahkan ke purge_user akan membuat test gagal.
func rowsOf(t *testing.T, a *app.App, user uuid.UUID, email string) map[string]int {
	t.Helper()
	ctx := context.Background()
	rows, err := a.DB.Query(ctx, `
		SELECT c.table_schema, c.table_name, c.column_name
		  FROM information_schema.columns c
		  JOIN information_schema.tables tb USING (table_schema, table_name)
		 WHERE tb.table_type = 'BASE TABLE'
		   AND c.column_name IN ('user_id', 'userId', 'used_by')
		   AND c.table_schema NOT IN ('pg_catalog', 'information_schema')`)
	must(t, err)
	var queries []string
	for rows.Next() {
		var schema, table, col string
		must(t, rows.Scan(&schema, &table, &col))
		queries = append(queries, fmt.Sprintf(`SELECT count(*) FROM %q.%q WHERE %q = $1`, schema, table, col))
	}
	must(t, rows.Err())
	if len(queries) < 10 {
		t.Fatalf("hanya %d tabel ber-user_id ditemukan; query katalog salah?", len(queries))
	}
	queries = append(queries,
		`SELECT count(*) FROM ledger.postings p JOIN ledger.journal_entries e ON e.id = p.entry_id WHERE e.user_id = $1`,
		`SELECT count(*) FROM ledger.allocation_postings p JOIN ledger.allocation_entries e ON e.id = p.entry_id WHERE e.user_id = $1`,
		`SELECT count(*) FROM budget.envelope_budgets b JOIN ledger.envelopes v ON v.id = b.envelope_id WHERE v.user_id = $1`,
		`SELECT count(*) FROM goals.goals g JOIN ledger.envelopes v ON v.id = g.envelope_id WHERE v.user_id = $1`,
		`SELECT count(*) FROM budget.rule_runs x JOIN budget.rules r ON r.id = x.rule_id WHERE r.user_id = $1`,
		`SELECT count(*) FROM credit.credit_terms t JOIN ledger.accounts a ON a.id = t.account_id WHERE a.user_id = $1`,
		`SELECT count(*) FROM credit.installments i JOIN ledger.accounts a ON a.id = i.account_id WHERE a.user_id = $1`,
		`SELECT count(*) FROM auth."user" WHERE id = $1`,
	)
	out := map[string]int{}
	for _, q := range queries {
		var n int
		must(t, a.DB.QueryRow(ctx, q, user).Scan(&n))
		out[q] = n
	}
	// Data pribadi tanpa kolom pemilik: email di undangan & token verifikasi.
	for _, q := range []string{
		`SELECT count(*) FROM auth.invite WHERE used_email = $1`,
		`SELECT count(*) FROM auth.verification WHERE identifier = $1`,
	} {
		var n int
		must(t, a.DB.QueryRow(ctx, q, email).Scan(&n))
		out[q] = n
	}
	return out
}

// usageTotals menjumlahkan SETIAP kolom angka di ai_usage_daily (kolom *_max memakai max),
// ditemukan dari katalog, untuk baris user ini + baris anonim (user nol). Purge memindahkan
// pemakaian user ke baris anonim, jadi totalnya harus tetap sama; kolom baru yang lupa dilebur
// di purge_user akan membuat angka ini berubah. Dibatasi ke dua user itu supaya test paket lain
// yang menulis ai_usage_daily secara paralel tidak mengganggu.
func usageTotals(t *testing.T, a *app.App, user uuid.UUID) map[string]string {
	t.Helper()
	ctx := context.Background()
	rows, err := a.DB.Query(ctx, `
		SELECT column_name FROM information_schema.columns
		 WHERE table_schema = 'aiquota' AND table_name = 'ai_usage_daily'
		   AND data_type IN ('smallint', 'integer', 'bigint', 'numeric')`)
	must(t, err)
	var cols []string
	for rows.Next() {
		var c string
		must(t, rows.Scan(&c))
		cols = append(cols, c)
	}
	must(t, rows.Err())
	if len(cols) < 8 {
		t.Fatalf("hanya %d kolom angka ditemukan: %v", len(cols), cols)
	}
	out := map[string]string{}
	for _, c := range cols {
		agg := "sum"
		if strings.HasSuffix(c, "_max") {
			agg = "max"
		}
		var v string
		must(t, a.DB.QueryRow(ctx, fmt.Sprintf(`SELECT coalesce(%s(%q), 0)::text FROM aiquota.ai_usage_daily WHERE user_id IN ($1, $2)`, agg, c),
			user, uuid.Nil).Scan(&v))
		out[c] = v
	}
	return out
}

func sameTotals(t *testing.T, label string, before, after map[string]string) {
	t.Helper()
	for c, v := range before {
		if after[c] != v {
			t.Errorf("%s: total ai_usage_daily.%s berubah %s → %s", label, c, v, after[c])
		}
	}
}

func TestExportThenDeleteRemovesEverything(t *testing.T) {
	a := newApp(t)
	ctx := context.Background()
	p := privacy.New(a.DB)
	userA, userB := uuid.New(), uuid.New()
	emailA, emailB := userA.String()+"@uji.test", userB.String()+"@uji.test"
	seedUser(t, a, userA, emailA)
	seedUser(t, a, userB, emailB)

	doc, err := p.Export(ctx, userA)
	must(t, err)
	s := string(doc)
	for _, want := range []string{`"format": "kira-export"`, emailA, `"BCA"`, `"Dana darurat"`, `"amount": "10000000.0000"`, `"credential"`, `"HP"`} {
		if !strings.Contains(s, want) {
			t.Errorf("ekspor tidak memuat %s", want)
		}
	}
	for _, secret := range []string{"hash-rahasia", "tok-" + userA.String(), emailB} {
		if strings.Contains(s, secret) {
			t.Errorf("ekspor membocorkan %q", secret)
		}
	}

	before := rowsOf(t, a, userA, emailA)
	beforeB := rowsOf(t, a, userB, emailB)
	for q, n := range before {
		if n == 0 && !strings.Contains(q, "credit_terms") && !strings.Contains(q, "used_by") {
			t.Logf("catatan: seed tidak mengisi %s", q)
		}
	}

	totals := usageTotals(t, a, userA)
	must(t, p.Delete(ctx, userA))
	sameTotals(t, "hapus A", totals, usageTotals(t, a, userA))
	for q, n := range rowsOf(t, a, userA, emailA) {
		if n != 0 {
			t.Errorf("setelah hapus masih ada %d baris: %s", n, q)
		}
	}
	afterB := rowsOf(t, a, userB, emailB)
	for q, n := range beforeB {
		if afterB[q] != n {
			t.Errorf("data user B berubah (%d → %d): %s", n, afterB[q], q)
		}
	}
	must(t, p.Delete(ctx, userA)) // aman diulang

	// User kedua di hari yang sama: baris anonim hari itu sudah ada, jadi jalur ON CONFLICT
	// (penjumlahan) yang diuji, bukan INSERT baru.
	userC := uuid.New()
	seedUser(t, a, userC, userC.String()+"@uji.test")
	totals = usageTotals(t, a, userC)
	must(t, p.Delete(ctx, userC))
	sameTotals(t, "hapus C", totals, usageTotals(t, a, userC))
	var invites int
	must(t, a.DB.QueryRow(ctx, `SELECT count(*) FROM auth.invite WHERE code = $1 AND used_at IS NOT NULL AND used_email = '(dihapus)'`,
		"T-"+strings.ToUpper(userC.String()[:8])).Scan(&invites))
	if invites != 1 {
		t.Errorf("undangan user C harus tetap tercatat terpakai tanpa email, dapat %d baris", invites)
	}

	// Pengecualian append-only hanya berlaku di dalam purge, dan hanya untuk DELETE.
	if _, err := a.DB.Exec(ctx, `DELETE FROM ledger.journal_entries WHERE user_id = $1`, userB); err == nil ||
		!strings.Contains(err.Error(), "append-only") {
		t.Errorf("DELETE ledger di luar purge = %v, mau ditolak append-only", err)
	}
	tx, err := a.DB.Begin(ctx)
	must(t, err)
	defer tx.Rollback(ctx)
	_, err = tx.Exec(ctx, `SELECT set_config('kira.purge_user', $1, true)`, userA.String())
	must(t, err)
	if _, err := tx.Exec(ctx, `DELETE FROM ledger.journal_entries WHERE user_id = $1`, userB); err == nil {
		t.Error("purge user A tidak boleh membuka DELETE jurnal user B")
	}
}

func TestExportOfUnknownUserIsEmpty(t *testing.T) {
	a := newApp(t)
	doc, err := privacy.New(a.DB).Export(context.Background(), uuid.New())
	must(t, err)
	if s := string(doc); !strings.Contains(s, `"accounts": []`) || !strings.Contains(s, `"user": null`) {
		t.Errorf("ekspor user tanpa data: %s", s)
	}
}
