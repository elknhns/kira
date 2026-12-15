// Package importer membaca mutasi rekening (CSV sekarang, PDF nanti) dan mencatatnya lewat ledger.
//
// Kartu modul
//
//   - Parse(content, Mapping, today): murni, tanpa DB. Menebak pemisah kolom, membaca tanggal
//     (dmy/ymd/mdy/dm, nama bulan id/en) dan nominal (ribuan titik/koma, CR/DB, kurung, kolom
//     debit+kredit). Baris yang tanggalnya tidak terbaca (judul, saldo, PEND) dilewati dan dihitung.
//     Key baris = hash(tanggal | nominal | keterangan ternormalisasi | urutan kemunculan di file).
//   - Preview(user, account, content, Mapping): Parse + status tiap baris: new, imported (key sudah
//     ada di ledger), possible_duplicate (akun yang sama sudah punya mutasi bernominal sama ±2 hari,
//     mis. dicatat manual), invalid. Plus saran kategori dari jurnal lama berketerangan sama,
//     kalau tidak ada: kategori "other"/"other_income". Tidak menulis apa pun.
//   - Commit(user, account, Mapping, []Decision): mencatat baris pilihan lewat ledger.Record dengan
//     idempotency key "import:<akun>:<key>", jadi impor ulang tidak menggandakan. Gagal per baris
//     tidak menghentikan baris lain. Menyimpan Mapping terakhir per akun (schema importer).
//   - File tidak pernah disimpan. Tidak menulis schema ledger sendiri.
//
// Test: task test:api -- ./internal/importer/...
package importer

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/shopspring/decimal"

	"kira/services/api/internal/importer/store"
	"kira/services/api/internal/ledger"
)

var ErrInvalid = errors.New("importer: isi tidak valid")

func invalidf(format string, a ...any) error {
	return fmt.Errorf("%w: "+format, append([]any{ErrInvalid}, a...)...)
}

const (
	MaxCommit     = 200 // baris per panggilan Commit; web mengirim bertahap
	duplicateDays = 2   // tanggal buku bank bisa mundur 1–2 hari dari tanggal dicatat manual
)

var wib = time.FixedZone("WIB", 7*3600)

type Importer struct {
	q      *store.Queries
	ledger *ledger.Ledger
	now    func() time.Time
}

func New(db store.DBTX, l *ledger.Ledger) *Importer {
	return &Importer{q: store.New(db), ledger: l, now: time.Now}
}

type Status string

const (
	StatusNew       Status = "new"
	StatusImported  Status = "imported"
	StatusDuplicate Status = "possible_duplicate"
	StatusInvalid   Status = "invalid"
)

type PreviewRow struct {
	Row
	Status            Status
	SuggestedCategory uuid.UUID // kosong bila tidak ada kategori yang cocok
}

type Preview struct {
	Parsed
	Rows []PreviewRow
}

// today: tanggal hari ini di WIB (user beta di Indonesia; UTC pagi hari masih "kemarin").
func (im *Importer) today() time.Time {
	n := im.now().In(wib)
	return time.Date(n.Year(), n.Month(), n.Day(), 0, 0, 0, 0, time.UTC)
}

// account: akun aset/utang aktif milik user, atau ErrNotFound.
func (im *Importer) account(ctx context.Context, user, id uuid.UUID) (ledger.Account, error) {
	accs, err := im.ledger.Accounts(ctx, user, ledger.Asset, ledger.Liability)
	if err != nil {
		return ledger.Account{}, err
	}
	for _, a := range accs {
		if a.ID == id {
			return a, nil
		}
	}
	return ledger.Account{}, ledger.ErrNotFound
}

func (im *Importer) Preview(ctx context.Context, user, account uuid.UUID, content string, m Mapping) (Preview, error) {
	if _, err := im.account(ctx, user, account); err != nil {
		return Preview{}, err
	}
	p, err := Parse(content, m, im.today())
	if err != nil {
		return Preview{}, err
	}
	out := Preview{Parsed: p}
	if len(p.Rows) == 0 {
		return out, nil
	}

	keys := make([]string, len(p.Rows))
	from, to := p.Rows[0].Date, p.Rows[0].Date
	for i, r := range p.Rows {
		keys[i] = ledgerKey(account, r.Key)
		if r.Date.Before(from) {
			from = r.Date
		}
		if r.Date.After(to) {
			to = r.Date
		}
	}
	existing, err := im.ledger.ExistingKeys(ctx, user, keys)
	if err != nil {
		return Preview{}, err
	}
	moves, err := im.ledger.Movements(ctx, user, account, from.AddDate(0, 0, -duplicateDays), to.AddDate(0, 0, duplicateDays))
	if err != nil {
		return Preview{}, err
	}
	suggest, err := im.suggester(ctx, user)
	if err != nil {
		return Preview{}, err
	}

	used := make([]bool, len(moves)) // satu mutasi manual hanya menandai satu baris
	for i, r := range p.Rows {
		pr := PreviewRow{Row: r, Status: StatusNew}
		switch {
		case r.Err != "":
			pr.Status = StatusInvalid
		case existing[keys[i]]:
			pr.Status = StatusImported
			// Jurnal impor sendiri juga muncul di moves; tandai terpakai supaya tidak dobel.
			claim(moves, used, r)
		case claim(moves, used, r):
			pr.Status = StatusDuplicate
		}
		if r.Err == "" {
			pr.SuggestedCategory = suggest(r.Description, r.Amount.IsPositive())
		}
		out.Rows = append(out.Rows, pr)
	}
	return out, nil
}

// claim: cari mutasi belum terpakai dengan nominal sama dan tanggal ±duplicateDays; tandai terpakai.
func claim(moves []ledger.Movement, used []bool, r Row) bool {
	for j, mv := range moves {
		if used[j] || !mv.Amount.Equal(r.Amount) {
			continue
		}
		if d := mv.Date.Sub(r.Date).Hours() / 24; d >= -duplicateDays && d <= duplicateDays {
			used[j] = true
			return true
		}
	}
	return false
}

// suggester: kategori terakhir untuk keterangan yang sama (dinormalisasi); kalau tidak ada,
// kategori "Lainnya"/"Pemasukan lain" bawaan onboarding.
func (im *Importer) suggester(ctx context.Context, user uuid.UUID) (func(desc string, income bool) uuid.UUID, error) {
	cats, err := im.ledger.Categories(ctx, user)
	if err != nil {
		return nil, err
	}
	kind := map[uuid.UUID]ledger.AccountType{}
	var otherExpense, otherIncome uuid.UUID
	for _, c := range cats {
		kind[c.ID] = c.Kind
		switch {
		case c.Kind == ledger.Expense && c.Subtype == "other":
			otherExpense = c.ID
		case c.Kind == ledger.Income && c.Subtype == "other_income":
			otherIncome = c.ID
		}
	}
	hints, err := im.ledger.CategoryHints(ctx, user)
	if err != nil {
		return nil, err
	}
	byDesc := map[string]map[ledger.AccountType]uuid.UUID{}
	for _, h := range hints { // terbaru dulu: yang pertama menang
		k := normalize(h.Description)
		t, ok := kind[h.Category]
		if k == "" || !ok {
			continue
		}
		if byDesc[k] == nil {
			byDesc[k] = map[ledger.AccountType]uuid.UUID{}
		}
		if _, seen := byDesc[k][t]; !seen {
			byDesc[k][t] = h.Category
		}
	}
	return func(desc string, income bool) uuid.UUID {
		want, fallback := ledger.Expense, otherExpense
		if income {
			want, fallback = ledger.Income, otherIncome
		}
		if id, ok := byDesc[normalize(desc)][want]; ok {
			return id
		}
		return fallback
	}, nil
}

func ledgerKey(account uuid.UUID, rowKey string) string {
	return "import:" + account.String() + ":" + rowKey
}

// Decision: satu baris yang dipilih user. Category untuk pengeluaran/pemasukan (sesuai tanda
// Amount), atau TransferAccount untuk pindah dana antar-akun sendiri. Envelope opsional.
type Decision struct {
	Key             string
	Date            time.Time
	Description     string
	Amount          decimal.Decimal
	Category        uuid.UUID
	TransferAccount uuid.UUID
	Envelope        uuid.UUID
}

type Failure struct {
	Key string
	Err error
}

type Result struct {
	Created  int
	Existing int
	Failed   []Failure
}

func validKey(k string) bool {
	if len(k) != 24 {
		return false
	}
	for _, c := range k {
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') {
			return false
		}
	}
	return true
}

func (im *Importer) Commit(ctx context.Context, user, account uuid.UUID, m Mapping, ds []Decision) (Result, error) {
	if len(ds) == 0 || len(ds) > MaxCommit {
		return Result{}, invalidf("kirim 1–%d baris per permintaan", MaxCommit)
	}
	if err := m.validate(); err != nil {
		return Result{}, err
	}
	if !m.Complete() {
		return Result{}, invalidf("pemetaan kolom belum lengkap")
	}
	if _, err := im.account(ctx, user, account); err != nil {
		return Result{}, err
	}
	keys := make([]string, len(ds))
	for i, d := range ds {
		if !validKey(d.Key) {
			return Result{}, invalidf("key baris tidak valid")
		}
		if (d.Category == uuid.Nil) == (d.TransferAccount == uuid.Nil) {
			return Result{}, invalidf("pilih kategori atau akun transfer untuk tiap baris")
		}
		keys[i] = ledgerKey(account, d.Key)
	}
	existing, err := im.ledger.ExistingKeys(ctx, user, keys)
	if err != nil {
		return Result{}, err
	}

	var res Result
	for i, d := range ds {
		if existing[keys[i]] {
			res.Existing++
			continue
		}
		if _, err := im.ledger.Record(ctx, user, txn(account, keys[i], d)); err != nil {
			if !errors.Is(err, ledger.ErrInvalidEntry) && !errors.Is(err, ledger.ErrNotFound) && !errors.Is(err, ledger.ErrCurrencyMismatch) {
				return res, err // gangguan DB: hentikan, sisanya aman dikirim ulang
			}
			res.Failed = append(res.Failed, Failure{Key: d.Key, Err: err})
			continue
		}
		res.Created++
	}
	raw, err := json.Marshal(m)
	if err != nil {
		return res, err
	}
	if err := im.q.SaveProfile(ctx, store.SaveProfileParams{UserID: user, AccountID: account, Mapping: raw}); err != nil {
		return res, err
	}
	return res, nil
}

func txn(account uuid.UUID, key string, d Decision) ledger.Txn {
	t := ledger.Txn{Date: d.Date, Amount: d.Amount.Abs(), Account: account, Note: d.Description, IdempotencyKey: key, Envelope: d.Envelope}
	out := d.Amount.IsNegative()
	switch {
	case d.TransferAccount != uuid.Nil && out:
		t.Kind, t.ToAccount = ledger.TxnTransfer, d.TransferAccount
	case d.TransferAccount != uuid.Nil:
		// Uang masuk dari akun sendiri: akun lain yang jadi sumber; amplop tidak berlaku.
		t.Kind, t.Account, t.ToAccount, t.Envelope = ledger.TxnTransfer, d.TransferAccount, account, uuid.Nil
	case out:
		t.Kind, t.Category = ledger.TxnExpense, d.Category
	default:
		t.Kind, t.Category, t.Envelope = ledger.TxnIncome, d.Category, uuid.Nil
	}
	return t
}

// Profile: pemetaan kolom terakhir untuk akun ini; ok false bila belum pernah impor.
func (im *Importer) Profile(ctx context.Context, user, account uuid.UUID) (m Mapping, ok bool, err error) {
	raw, err := im.q.GetProfile(ctx, store.GetProfileParams{UserID: user, AccountID: account})
	if errors.Is(err, pgx.ErrNoRows) {
		return Mapping{}, false, nil
	}
	if err != nil {
		return Mapping{}, false, err
	}
	if err := json.Unmarshal(raw, &m); err != nil {
		return Mapping{}, false, err
	}
	return m, true, nil
}
