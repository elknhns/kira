package importer_test

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"kira/services/api/internal/importer"
	"kira/services/api/internal/ledger"
	"kira/services/api/internal/platform"
)

func ip(i int) *int { return &i }

func d(s string) decimal.Decimal { return decimal.RequireFromString(s) }

const statement = `Tanggal,Keterangan,Nominal
01/11/2026,TRSF E-BANKING DB 0111/WS1 KOPI KENANGAN,-25000
01/11/2026,TRSF E-BANKING DB 0111/WS2 KOPI KENANGAN,-25000
03/11/2026,Makan siang,-45000
25/11/2026,GAJI PT CONTOH,10000000
26/11/2026,TOPUP EWALLET,-500000
`

func TestPreviewAndCommit(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL tidak diisi")
	}
	ctx := context.Background()
	db, err := platform.Connect(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(db.Close)
	l := ledger.New(db)
	im := importer.New(db, l)
	user := uuid.New()
	mk := func(name string, typ ledger.AccountType, sub string) uuid.UUID {
		id, err := l.CreateAccount(ctx, user, ledger.NewAccount{Name: name, Type: typ, Subtype: sub, Currency: "IDR", OnBudget: typ == ledger.Asset})
		if err != nil {
			t.Fatal(err)
		}
		return id
	}
	bank, wallet := mk("BCA", ledger.Asset, "bank"), mk("GoPay", ledger.Asset, "ewallet")
	salary, food := mk("Gaji", ledger.Income, "salary"), mk("Makan", ledger.Expense, "food")
	other := mk("Lainnya", ledger.Expense, "other")
	coffee := mk("Kopi", ledger.Expense, "custom")
	env, err := l.CreateEnvelope(ctx, user, "Jajan", ledger.EnvelopeSpending, 1)
	if err != nil {
		t.Fatal(err)
	}

	// Kopi pernah diimpor dengan keterangan bank yang sama (nomor referensi beda) → saran Kopi.
	day := func(s string) time.Time { v, _ := time.Parse(time.DateOnly, s); return v }
	if _, err := l.Record(ctx, user, ledger.Txn{Kind: ledger.TxnExpense, Date: day("2026-10-01"), Amount: d("20000"), Account: bank, Category: coffee, Note: "TRSF E-BANKING DB 0110/WS9 KOPI KENANGAN", IdempotencyKey: "old"}); err != nil {
		t.Fatal(err)
	}
	// Makan siang sudah dicatat manual sehari sesudahnya → kemungkinan duplikat.
	if _, err := l.Record(ctx, user, ledger.Txn{Kind: ledger.TxnExpense, Date: day("2026-11-04"), Amount: d("45000"), Account: bank, Category: food, IdempotencyKey: "manual"}); err != nil {
		t.Fatal(err)
	}

	m := importer.Mapping{SkipRows: 1, DateCol: ip(0), DateFormat: importer.DMY, DescCols: []int{1}, AmountCol: ip(2)}
	p, err := im.Preview(ctx, user, bank, statement, m)
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Rows) != 5 {
		t.Fatalf("rows %d", len(p.Rows))
	}
	wantStatus := []importer.Status{importer.StatusNew, importer.StatusNew, importer.StatusDuplicate, importer.StatusNew, importer.StatusNew}
	wantCat := []uuid.UUID{coffee, coffee, other, uuid.Nil, other}
	for i, r := range p.Rows {
		if r.Status != wantStatus[i] || r.SuggestedCategory != wantCat[i] {
			t.Errorf("row %d (%s): status %s cat %s", i, r.Description, r.Status, r.SuggestedCategory)
		}
	}

	var ds []importer.Decision
	for i, r := range p.Rows {
		dec := importer.Decision{Key: r.Key, Date: r.Date, Description: r.Description, Amount: r.Amount, Category: r.SuggestedCategory}
		switch i {
		case 2:
			continue // duplikat: dilewati
		case 0, 1:
			dec.Envelope = env
		case 3:
			dec.Category = salary
		case 4:
			dec.Category, dec.TransferAccount = uuid.Nil, wallet
		}
		ds = append(ds, dec)
	}
	res, err := im.Commit(ctx, user, bank, m, ds)
	if err != nil || res.Created != 4 || res.Existing != 0 || len(res.Failed) != 0 {
		t.Fatalf("commit: %+v %v", res, err)
	}
	// Impor ulang: semua sudah ada, saldo tidak berubah.
	if res, err = im.Commit(ctx, user, bank, m, ds); err != nil || res.Created != 0 || res.Existing != 4 {
		t.Fatalf("commit ulang: %+v %v", res, err)
	}
	accs, _ := l.Accounts(ctx, user, ledger.Asset)
	for _, a := range accs {
		want := map[uuid.UUID]string{bank: "9385000", wallet: "500000"}[a.ID] // -20k -45k -25k -25k +10jt -500k
		if !a.Balance.Equal(d(want)) {
			t.Errorf("saldo %s = %s, mau %s", a.Name, a.Balance, want)
		}
	}
	envs, _ := l.Envelopes(ctx, user)
	for _, e := range envs {
		if e.ID == env && !e.Balance.Equal(d("-50000")) {
			t.Errorf("amplop Jajan = %s, mau -50000", e.Balance)
		}
	}

	p, err = im.Preview(ctx, user, bank, statement, m)
	if err != nil {
		t.Fatal(err)
	}
	for i, r := range p.Rows {
		want := importer.StatusImported
		if i == 2 {
			want = importer.StatusDuplicate
		}
		if r.Status != want {
			t.Errorf("preview ulang row %d: %s", i, r.Status)
		}
	}

	saved, ok, err := im.Profile(ctx, user, bank)
	if err != nil || !ok || *saved.AmountCol != 2 || saved.SkipRows != 1 {
		t.Errorf("profile %+v %v %v", saved, ok, err)
	}
	if _, ok, _ := im.Profile(ctx, user, wallet); ok {
		t.Error("akun tanpa impor tidak punya profil")
	}

	// Akun milik user lain tidak bisa dipakai.
	if _, err := im.Preview(ctx, uuid.New(), bank, statement, m); err != ledger.ErrNotFound {
		t.Errorf("akun user lain: %v", err)
	}
}
