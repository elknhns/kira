package ledger

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shopspring/decimal"

	"kira/services/api/internal/ledger/store"
	"kira/services/api/internal/platform"
)

var (
	ErrUnbalanced       = errors.New("ledger: jurnal tidak seimbang per mata uang")
	ErrCurrencyMismatch = errors.New("ledger: mata uang tidak cocok")
	ErrAccountClosed    = errors.New("ledger: akun sudah diarsipkan")
	ErrNotFound         = errors.New("ledger: akun atau amplop tidak ditemukan")
	ErrInvalidEntry     = errors.New("ledger: jurnal tidak valid")
	ErrAccountNotEmpty  = errors.New("ledger: saldo akun belum nol")
)

type AccountType string

const (
	Asset     AccountType = "asset"
	Liability AccountType = "liability"
	Income    AccountType = "income"
	Expense   AccountType = "expense"
	Equity    AccountType = "equity"
)

type EntryKind string

const (
	KindNormal    EntryKind = "normal"
	KindOpening   EntryKind = "opening"
	KindFX        EntryKind = "fx_conversion"
	KindValuation EntryKind = "valuation"
)

type EnvelopeKind string

const (
	EnvelopePool       EnvelopeKind = "pool"
	EnvelopeUnassigned EnvelopeKind = "unassigned"
	EnvelopeSpending   EnvelopeKind = "spending"
	EnvelopeGoal       EnvelopeKind = "goal"
)

type NewAccount struct {
	Name     string
	Type     AccountType
	Subtype  string // bank, ewallet, credit_card, salary, food, ...
	Currency string
	OnBudget bool // MVP: hanya aset IDR
}

type Account struct {
	ID        uuid.UUID
	Name      string
	Type      AccountType
	Subtype   string
	Currency  string
	OnBudget  bool
	Balance   decimal.Decimal // saldo natural, lihat doc.go
	CreatedAt time.Time
}

type Posting struct {
	AccountID uuid.UUID
	Amount    decimal.Decimal // + debit, − kredit, dalam mata uang akun
}

type NewEntry struct {
	Date        time.Time
	Description string
	Kind        EntryKind // kosong = normal
	Postings    []Posting
	// Envelope menampung uang keluar dari akun on-budget (mis. amplop Makan).
	// Kosong = diambil dari Belum dialokasikan.
	Envelope uuid.UUID
	// IdempotencyKey: jurnal dengan key yang sama tidak ditulis dua kali.
	IdempotencyKey string
}

type Envelope struct {
	ID        uuid.UUID
	Name      string
	Kind      EnvelopeKind
	SortOrder int32
	Balance   decimal.Decimal
}

type Ledger struct{ db *pgxpool.Pool }

func New(db *pgxpool.Pool) *Ledger { return &Ledger{db: db} }

// OpenAccount membuat akun aset/utang beserta jurnal pembuka (lawan: akun ekuitas "Saldo awal"
// per mata uang, dibuat bila belum ada). balance = saldo natural (aset dimiliki, utang terutang), ≥ 0.
func (l *Ledger) OpenAccount(ctx context.Context, user uuid.UUID, a NewAccount, balance decimal.Decimal, date time.Time) (uuid.UUID, error) {
	if a.Type != Asset && a.Type != Liability {
		return uuid.Nil, fmt.Errorf("%w: hanya akun aset atau utang", ErrInvalidEntry)
	}
	if balance.IsNegative() {
		return uuid.Nil, fmt.Errorf("%w: saldo awal tidak boleh negatif", ErrInvalidEntry)
	}
	id, err := l.CreateAccount(ctx, user, a)
	if err != nil || balance.IsZero() {
		return id, err
	}
	return id, l.PostOpening(ctx, user, id, a.Type, a.Currency, balance, date)
}

// PostOpening mencatat saldo awal satu akun (idempoten per akun).
func (l *Ledger) PostOpening(ctx context.Context, user, account uuid.UUID, typ AccountType, currency string, balance decimal.Decimal, date time.Time) error {
	equity, err := l.openingEquity(ctx, user, currency)
	if err != nil {
		return err
	}
	amt := balance
	if typ == Liability {
		amt = amt.Neg() // utang = kredit
	}
	_, err = l.Post(ctx, user, NewEntry{
		Date: date, Description: "Saldo awal", Kind: KindOpening, IdempotencyKey: "opening:" + account.String(),
		Postings: []Posting{{AccountID: account, Amount: amt}, {AccountID: equity, Amount: amt.Neg()}},
	})
	return err
}

func (l *Ledger) openingEquity(ctx context.Context, user uuid.UUID, currency string) (uuid.UUID, error) {
	accs, err := l.Accounts(ctx, user, Equity)
	if err != nil {
		return uuid.Nil, err
	}
	for _, a := range accs {
		if a.Subtype == "opening" && a.Currency == currency {
			return a.ID, nil
		}
	}
	name := "Saldo awal"
	if currency != "IDR" {
		name += " " + currency
	}
	return l.CreateAccount(ctx, user, NewAccount{Name: name, Type: Equity, Subtype: "opening", Currency: currency})
}

// RenameAccount mengganti nama akun aktif milik user. ErrNotFound bila bukan miliknya atau sudah diarsipkan.
func (l *Ledger) RenameAccount(ctx context.Context, user, id uuid.UUID, name string) error {
	n, err := store.New(l.db).RenameAccount(ctx, store.RenameAccountParams{ID: id, UserID: user, Name: name})
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

// ArchiveAccount menyembunyikan akun bersaldo nol. Riwayat jurnalnya tetap (append-only);
// akun arsip tidak bisa diposting lagi (ErrAccountClosed). ErrAccountNotEmpty bila saldo ≠ 0.
func (l *Ledger) ArchiveAccount(ctx context.Context, user, id uuid.UUID) error {
	q := store.New(l.db)
	n, err := q.ArchiveAccount(ctx, store.ArchiveAccountParams{ID: id, UserID: user})
	if err != nil || n == 1 {
		return err
	}
	owned, err := q.AccountOwnedActive(ctx, store.AccountOwnedActiveParams{ID: id, UserID: user})
	if err != nil {
		return err
	}
	if owned {
		return ErrAccountNotEmpty
	}
	return ErrNotFound
}

// CreateAccount membuat akun. Akun on-budget pertama juga menyiapkan amplop sistem (pool & Belum dialokasikan).
func (l *Ledger) CreateAccount(ctx context.Context, user uuid.UUID, a NewAccount) (uuid.UUID, error) {
	if a.OnBudget && (a.Type != Asset || a.Currency != "IDR") {
		return uuid.Nil, fmt.Errorf("%w: akun on-budget harus aset IDR", ErrInvalidEntry)
	}
	var id uuid.UUID
	err := platform.InTx(ctx, l.db, func(tx pgx.Tx) error {
		q := store.New(tx)
		row, err := q.CreateAccount(ctx, store.CreateAccountParams{
			UserID: user, Name: a.Name, Type: store.LedgerAccountType(a.Type),
			Subtype: a.Subtype, Currency: a.Currency, OnBudget: a.OnBudget,
		})
		if err != nil {
			return err
		}
		id = row.ID
		if a.OnBudget {
			_, err = systemEnvelopes(ctx, q, user)
		}
		return err
	})
	return id, mapErr(err)
}

// Accounts mengembalikan akun aktif user beserta saldo natural. types kosong = semua tipe.
func (l *Ledger) Accounts(ctx context.Context, user uuid.UUID, types ...AccountType) ([]Account, error) {
	rows, err := store.New(l.db).AccountsWithBalance(ctx, user)
	if err != nil {
		return nil, mapErr(err)
	}
	want := map[AccountType]bool{}
	for _, t := range types {
		want[t] = true
	}
	out := make([]Account, 0, len(rows))
	for _, r := range rows {
		t := AccountType(r.Type)
		if len(want) > 0 && !want[t] {
			continue
		}
		bal := r.Balance
		if t == Liability || t == Income || t == Equity {
			bal = bal.Neg() // saldo kredit ditampilkan positif
		}
		out = append(out, Account{
			ID: r.ID, Name: r.Name, Type: t, Subtype: r.Subtype, Currency: r.Currency,
			OnBudget: r.OnBudget, Balance: bal, CreatedAt: r.CreatedAt,
		})
	}
	return out, nil
}

// Post mencatat satu jurnal. Validasi seimbang per mata uang terjadi di sini dan
// juga di database (constraint trigger), jadi tidak ada jalan pintas.
func (l *Ledger) Post(ctx context.Context, user uuid.UUID, e NewEntry) (uuid.UUID, error) {
	if len(e.Postings) < 2 || e.Description == "" || e.Date.IsZero() {
		return uuid.Nil, fmt.Errorf("%w: butuh tanggal, deskripsi, dan minimal 2 posting", ErrInvalidEntry)
	}
	if e.Kind == "" {
		e.Kind = KindNormal
	}
	var id uuid.UUID
	err := platform.InTx(ctx, l.db, func(tx pgx.Tx) error {
		q := store.New(tx)
		var key *string
		if e.IdempotencyKey != "" {
			key = &e.IdempotencyKey
			existing, err := q.JournalEntryByKey(ctx, store.JournalEntryByKeyParams{UserID: user, IdempotencyKey: key})
			if err == nil {
				id = existing
				return nil
			}
			if !errors.Is(err, pgx.ErrNoRows) {
				return err
			}
		}

		sums := map[string]decimal.Decimal{}
		onBudget := decimal.Zero
		currencies := make([]string, len(e.Postings))
		for i, p := range e.Postings {
			if p.Amount.IsZero() {
				return fmt.Errorf("%w: nominal posting tidak boleh nol", ErrInvalidEntry)
			}
			acc, err := q.AccountForPosting(ctx, p.AccountID)
			if errors.Is(err, pgx.ErrNoRows) || (err == nil && acc.UserID != user) {
				return ErrNotFound
			}
			if err != nil {
				return err
			}
			if acc.ArchivedAt != nil {
				return ErrAccountClosed
			}
			currencies[i] = acc.Currency
			sums[acc.Currency] = sums[acc.Currency].Add(p.Amount)
			if acc.OnBudget {
				onBudget = onBudget.Add(p.Amount)
			}
		}
		for _, s := range sums {
			if !s.IsZero() {
				return ErrUnbalanced
			}
		}

		var err error
		id, err = q.InsertJournalEntry(ctx, store.InsertJournalEntryParams{
			UserID: user, EntryDate: e.Date, Description: e.Description,
			Kind: store.LedgerEntryKind(e.Kind), IdempotencyKey: key,
		})
		if err != nil {
			return err
		}
		for i, p := range e.Postings {
			if err := q.InsertPosting(ctx, store.InsertPostingParams{
				EntryID: id, AccountID: p.AccountID, Currency: currencies[i], Amount: p.Amount,
			}); err != nil {
				return err
			}
		}
		if onBudget.IsZero() {
			return nil
		}
		return mirror(ctx, q, user, id, e, onBudget)
	})
	return id, mapErr(err)
}

// mirror menulis cermin jurnal di buku amplop: uang masuk ke rekening on-budget
// masuk ke Belum dialokasikan; uang keluar diambil dari amplop yang dipilih.
func mirror(ctx context.Context, q *store.Queries, user, journalID uuid.UUID, e NewEntry, delta decimal.Decimal) error {
	var env uuid.UUID
	if delta.IsNegative() && e.Envelope != uuid.Nil {
		if err := checkEnvelope(ctx, q, user, e.Envelope); err != nil {
			return err
		}
		env = e.Envelope
	}
	return mirrorTo(ctx, q, user, journalID, e.Date, delta, env)
}

// mirrorTo menulis cermin ke amplop env (kosong = Belum dialokasikan) dengan pasangan di pool.
func mirrorTo(ctx context.Context, q *store.Queries, user, journalID uuid.UUID, date time.Time, delta decimal.Decimal, env uuid.UUID) error {
	sys, err := systemEnvelopes(ctx, q, user)
	if err != nil {
		return err
	}
	if env == uuid.Nil {
		env = sys.unassigned
	}
	alloc, err := q.InsertAllocationEntry(ctx, store.InsertAllocationEntryParams{
		UserID: user, EntryDate: date, Source: "mirror", JournalEntryID: uuid.NullUUID{UUID: journalID, Valid: true},
	})
	if err != nil {
		return err
	}
	if err := q.InsertAllocationPosting(ctx, store.InsertAllocationPostingParams{EntryID: alloc, EnvelopeID: env, Amount: delta}); err != nil {
		return err
	}
	return q.InsertAllocationPosting(ctx, store.InsertAllocationPostingParams{EntryID: alloc, EnvelopeID: sys.pool, Amount: delta.Neg()})
}

// CreateEnvelope membuat amplop spending atau goal. Amplop sistem dibuat otomatis.
func (l *Ledger) CreateEnvelope(ctx context.Context, user uuid.UUID, name string, kind EnvelopeKind, sortOrder int32) (uuid.UUID, error) {
	if kind != EnvelopeSpending && kind != EnvelopeGoal {
		return uuid.Nil, fmt.Errorf("%w: jenis amplop harus spending atau goal", ErrInvalidEntry)
	}
	var id uuid.UUID
	err := platform.InTx(ctx, l.db, func(tx pgx.Tx) error {
		q := store.New(tx)
		if _, err := systemEnvelopes(ctx, q, user); err != nil {
			return err
		}
		var err error
		id, err = q.CreateEnvelope(ctx, store.CreateEnvelopeParams{UserID: user, Name: name, Kind: store.LedgerEnvelopeKind(kind), SortOrder: sortOrder})
		return err
	})
	return id, mapErr(err)
}

// Envelopes mengembalikan amplop aktif beserta saldonya (tanpa pool, yang hanya cermin internal).
func (l *Ledger) Envelopes(ctx context.Context, user uuid.UUID) ([]Envelope, error) {
	rows, err := store.New(l.db).EnvelopesWithBalance(ctx, user)
	if err != nil {
		return nil, mapErr(err)
	}
	out := make([]Envelope, 0, len(rows))
	for _, r := range rows {
		if EnvelopeKind(r.Kind) == EnvelopePool {
			continue
		}
		out = append(out, Envelope{ID: r.ID, Name: r.Name, Kind: EnvelopeKind(r.Kind), SortOrder: r.SortOrder, Balance: r.Balance})
	}
	return out, nil
}

// Move memindahkan dana antar amplop (bukan pool). Saldo amplop boleh negatif ("jebol").
func (l *Ledger) Move(ctx context.Context, user, from, to uuid.UUID, amount decimal.Decimal, date time.Time, idempotencyKey string) error {
	if !amount.IsPositive() || from == to {
		return fmt.Errorf("%w: nominal harus > 0 dan amplop berbeda", ErrInvalidEntry)
	}
	err := platform.InTx(ctx, l.db, func(tx pgx.Tx) error {
		q := store.New(tx)
		var key *string
		if idempotencyKey != "" {
			key = &idempotencyKey
			_, err := q.AllocationEntryByKey(ctx, store.AllocationEntryByKeyParams{UserID: user, IdempotencyKey: key})
			if err == nil {
				return nil
			}
			if !errors.Is(err, pgx.ErrNoRows) {
				return err
			}
		}
		for _, env := range []uuid.UUID{from, to} {
			if err := checkEnvelope(ctx, q, user, env); err != nil {
				return err
			}
		}
		alloc, err := q.InsertAllocationEntry(ctx, store.InsertAllocationEntryParams{UserID: user, EntryDate: date, Source: "manual", IdempotencyKey: key})
		if err != nil {
			return err
		}
		if err := q.InsertAllocationPosting(ctx, store.InsertAllocationPostingParams{EntryID: alloc, EnvelopeID: to, Amount: amount}); err != nil {
			return err
		}
		return q.InsertAllocationPosting(ctx, store.InsertAllocationPostingParams{EntryID: alloc, EnvelopeID: from, Amount: amount.Neg()})
	})
	return mapErr(err)
}

// UnassignedEnvelope mengembalikan id amplop Belum dialokasikan milik user (dibuat kalau belum ada).
func (l *Ledger) UnassignedEnvelope(ctx context.Context, user uuid.UUID) (uuid.UUID, error) {
	var id uuid.UUID
	err := platform.InTx(ctx, l.db, func(tx pgx.Tx) error {
		sys, err := systemEnvelopes(ctx, store.New(tx), user)
		id = sys.unassigned
		return err
	})
	return id, mapErr(err)
}

type sysEnvelopes struct{ pool, unassigned uuid.UUID }

func systemEnvelopes(ctx context.Context, q *store.Queries, user uuid.UUID) (sysEnvelopes, error) {
	get := func(kind EnvelopeKind, name string, order int32) (uuid.UUID, error) {
		id, err := q.SystemEnvelope(ctx, store.SystemEnvelopeParams{UserID: user, Kind: store.LedgerEnvelopeKind(kind)})
		if errors.Is(err, pgx.ErrNoRows) {
			return q.CreateEnvelope(ctx, store.CreateEnvelopeParams{UserID: user, Name: name, Kind: store.LedgerEnvelopeKind(kind), SortOrder: order})
		}
		return id, err
	}
	pool, err := get(EnvelopePool, "Pool", -2)
	if err != nil {
		return sysEnvelopes{}, err
	}
	un, err := get(EnvelopeUnassigned, "Belum dialokasikan", -1)
	return sysEnvelopes{pool: pool, unassigned: un}, err
}

func checkEnvelope(ctx context.Context, q *store.Queries, user, env uuid.UUID) error {
	o, err := q.EnvelopeOwner(ctx, env)
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && (o.UserID != user || EnvelopeKind(o.Kind) == EnvelopePool)) {
		return ErrNotFound
	}
	return err
}

func isUniqueViolation(err error, constraint string) bool {
	var pg *pgconn.PgError
	return errors.As(err, &pg) && pg.Code == "23505" && pg.ConstraintName == constraint
}

// mapErr menerjemahkan error Postgres menjadi error domain, supaya error mentah tidak bocor.
func mapErr(err error) error {
	var pg *pgconn.PgError
	if !errors.As(err, &pg) {
		return err
	}
	switch {
	case pg.Hint == "ENTRY_UNBALANCED":
		return ErrUnbalanced
	case pg.Code == "23503" && pg.ConstraintName == "postings_account_id_currency_fkey":
		return ErrCurrencyMismatch
	}
	return fmt.Errorf("ledger: %s", pg.Message)
}
