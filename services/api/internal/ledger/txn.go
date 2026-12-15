package ledger

import (
	"context"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"kira/services/api/internal/ledger/store"
)

// TxnKind adalah bentuk transaksi yang dicatat user; Record menerjemahkannya ke posting.
type TxnKind string

const (
	TxnExpense  TxnKind = "expense"  // akun aset/utang → kategori pengeluaran
	TxnIncome   TxnKind = "income"   // sumber pemasukan → akun aset/utang
	TxnTransfer TxnKind = "transfer" // akun → akun (beda mata uang = tukar valas)
)

// Txn: Amount selalu positif dalam mata uang Account. Untuk transfer beda mata uang,
// ToAmount = nominal yang diterima di ToAccount (kurs tersirat); sama mata uang → diabaikan.
type Txn struct {
	Kind      TxnKind
	Date      time.Time
	Amount    decimal.Decimal
	Account   uuid.UUID // sumber (pengeluaran/transfer) atau tujuan (pemasukan)
	Category  uuid.UUID // akun expense/income; kosong untuk transfer
	ToAccount uuid.UUID // transfer saja
	ToAmount  decimal.Decimal
	// Envelope: amplop yang menanggung uang keluar dari akun on-budget. Kosong = Belum dialokasikan.
	Envelope       uuid.UUID
	Note           string
	IdempotencyKey string
}

// Category adalah akun pemasukan/pengeluaran (kategori = akun, lihat 00001_init.sql).
type Category struct {
	ID           uuid.UUID
	Name         string
	Kind         AccountType // Income | Expense
	Subtype      string
	LastEnvelope uuid.UUID // amplop terakhir untuk kategori pengeluaran ini; kosong bila belum ada
}

func invalidf(format string, a ...any) error {
	return fmt.Errorf("%w: "+format, append([]any{ErrInvalidEntry}, a...)...)
}

// Record mencatat satu transaksi user sebagai jurnal seimbang (idempoten lewat IdempotencyKey).
// Uang keluar dari akun on-budget diambil dari t.Envelope; uang masuk ke Belum dialokasikan.
// Tukar valas memakai akun ekuitas "Selisih kurs" per mata uang supaya tiap mata uang tetap seimbang.
func (l *Ledger) Record(ctx context.Context, user uuid.UUID, t Txn) (uuid.UUID, error) {
	if !t.Amount.IsPositive() {
		return uuid.Nil, invalidf("nominal harus lebih dari nol")
	}
	if t.Date.IsZero() {
		return uuid.Nil, invalidf("tanggal wajib diisi")
	}
	note := strings.TrimSpace(t.Note)
	if utf8.RuneCountInString(note) > 140 {
		return uuid.Nil, invalidf("catatan maksimal 140 karakter")
	}
	accs, err := l.byID(ctx, user)
	if err != nil {
		return uuid.Nil, err
	}
	from, ok := accs[t.Account]
	if !ok {
		return uuid.Nil, ErrNotFound
	}
	if from.Type != Asset && from.Type != Liability {
		return uuid.Nil, invalidf("akun harus aset atau utang")
	}

	e := NewEntry{Date: t.Date, Kind: KindNormal, IdempotencyKey: t.IdempotencyKey}
	switch t.Kind {
	case TxnExpense, TxnIncome:
		cat, ok := accs[t.Category]
		if !ok {
			return uuid.Nil, ErrNotFound
		}
		want := Expense
		if t.Kind == TxnIncome {
			want = Income
		}
		if cat.Type != want {
			return uuid.Nil, invalidf("kategori harus akun %s", want)
		}
		if cat.Currency != from.Currency {
			return uuid.Nil, ErrCurrencyMismatch
		}
		amt := t.Amount
		if t.Kind == TxnIncome {
			amt = amt.Neg() // pemasukan: kategori dikredit, akun didebit
		}
		e.Postings = []Posting{{AccountID: cat.ID, Amount: amt}, {AccountID: from.ID, Amount: amt.Neg()}}
		e.Description = describe(note, cat.Name)
	case TxnTransfer:
		to, ok := accs[t.ToAccount]
		if !ok {
			return uuid.Nil, ErrNotFound
		}
		if to.ID == from.ID {
			return uuid.Nil, invalidf("akun asal dan tujuan sama")
		}
		if to.Type != Asset && to.Type != Liability {
			return uuid.Nil, invalidf("akun tujuan harus aset atau utang")
		}
		e.Description = describe(note, from.Name+" → "+to.Name)
		if to.Currency == from.Currency {
			e.Postings = []Posting{{AccountID: from.ID, Amount: t.Amount.Neg()}, {AccountID: to.ID, Amount: t.Amount}}
			break
		}
		if !t.ToAmount.IsPositive() {
			return uuid.Nil, invalidf("nominal diterima wajib diisi untuk tukar %s → %s", from.Currency, to.Currency)
		}
		fxFrom, err := l.fxAccount(ctx, user, accs, from.Currency)
		if err != nil {
			return uuid.Nil, err
		}
		fxTo, err := l.fxAccount(ctx, user, accs, to.Currency)
		if err != nil {
			return uuid.Nil, err
		}
		e.Kind = KindFX
		e.Postings = []Posting{
			{AccountID: from.ID, Amount: t.Amount.Neg()}, {AccountID: fxFrom, Amount: t.Amount},
			{AccountID: fxTo, Amount: t.ToAmount.Neg()}, {AccountID: to.ID, Amount: t.ToAmount},
		}
	default:
		return uuid.Nil, invalidf("jenis transaksi tidak dikenal: %q", t.Kind)
	}
	e.Envelope = t.Envelope
	return l.Post(ctx, user, e)
}

func describe(note, fallback string) string {
	if note != "" {
		return note
	}
	return fallback
}

// byID: semua akun aktif user, untuk validasi kepemilikan & tipe dalam satu query.
func (l *Ledger) byID(ctx context.Context, user uuid.UUID) (map[uuid.UUID]Account, error) {
	all, err := l.Accounts(ctx, user)
	if err != nil {
		return nil, err
	}
	m := make(map[uuid.UUID]Account, len(all))
	for _, a := range all {
		m[a.ID] = a
	}
	return m, nil
}

// fxAccount: akun ekuitas "Selisih kurs" untuk satu mata uang (dibuat saat pertama dipakai).
func (l *Ledger) fxAccount(ctx context.Context, user uuid.UUID, accs map[uuid.UUID]Account, currency string) (uuid.UUID, error) {
	for _, a := range accs {
		if a.Type == Equity && a.Subtype == "fx" && a.Currency == currency {
			return a.ID, nil
		}
	}
	return l.CreateAccount(ctx, user, NewAccount{Name: "Selisih kurs " + currency, Type: Equity, Subtype: "fx", Currency: currency})
}

// Categories: kategori pemasukan & pengeluaran aktif, dengan amplop terakhir per kategori pengeluaran.
func (l *Ledger) Categories(ctx context.Context, user uuid.UUID) ([]Category, error) {
	accs, err := l.Accounts(ctx, user, Income, Expense)
	if err != nil {
		return nil, err
	}
	rows, err := store.New(l.db).LastEnvelopeByCategory(ctx, user)
	if err != nil {
		return nil, mapErr(err)
	}
	last := make(map[uuid.UUID]uuid.UUID, len(rows))
	for _, r := range rows {
		last[r.CategoryID] = r.EnvelopeID
	}
	out := make([]Category, 0, len(accs))
	for _, a := range accs {
		out = append(out, Category{ID: a.ID, Name: a.Name, Kind: a.Type, Subtype: a.Subtype, LastEnvelope: last[a.ID]})
	}
	return out, nil
}

// CreateCategory membuat kategori baru, atau mengembalikan yang sudah ada dengan nama sama
// (tanpa beda huruf besar/kecil) supaya klik ganda tidak menggandakan.
func (l *Ledger) CreateCategory(ctx context.Context, user uuid.UUID, name string, kind AccountType, subtype string) (uuid.UUID, error) {
	name = strings.TrimSpace(name)
	if n := utf8.RuneCountInString(name); n < 1 || n > 60 {
		return uuid.Nil, invalidf("nama kategori 1–60 karakter")
	}
	if kind != Income && kind != Expense {
		return uuid.Nil, invalidf("kategori harus pemasukan atau pengeluaran")
	}
	if subtype == "" {
		subtype = "custom"
	}
	accs, err := l.Accounts(ctx, user, kind)
	if err != nil {
		return uuid.Nil, err
	}
	for _, a := range accs {
		if strings.EqualFold(a.Name, name) {
			return a.ID, nil
		}
	}
	return l.CreateAccount(ctx, user, NewAccount{Name: name, Type: kind, Subtype: subtype, Currency: "IDR"})
}
