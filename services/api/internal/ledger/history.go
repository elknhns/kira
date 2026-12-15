package ledger

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/shopspring/decimal"

	"kira/services/api/internal/ledger/store"
	"kira/services/api/internal/platform"
)

// KindReversal menandai jurnal balik (koreksi). Jurnal asli tidak pernah diubah.
const KindReversal EntryKind = "reversal"

// ErrAlreadyReversed: satu jurnal hanya bisa dibalik sekali (dijaga juga oleh UNIQUE di database).
var ErrAlreadyReversed = errors.New("ledger: jurnal sudah dibalik")

// EntryPosting adalah satu baris jurnal beserta info akunnya, untuk tampilan riwayat.
type EntryPosting struct {
	AccountID   uuid.UUID
	AccountName string
	AccountType AccountType
	Subtype     string
	Currency    string
	Amount      decimal.Decimal // + debit, − kredit (mentah, bukan saldo natural)
}

type Entry struct {
	ID          uuid.UUID
	Date        time.Time
	Description string
	Kind        EntryKind
	ReversesID  uuid.NullUUID // jurnal ini membalik jurnal lain
	ReversedBy  uuid.NullUUID // jurnal ini sudah dibalik oleh jurnal lain
	Postings    []EntryPosting
}

type EntryFilter struct {
	AccountID uuid.UUID  // kosong = semua akun (kategori juga akun)
	From, To  *time.Time // rentang tanggal inklusif; nil = terbuka
	Cursor    string     // dari EntryPage.NextCursor
	Limit     int        // default 30, maksimal 100
}

type EntryPage struct {
	Entries    []Entry
	NextCursor string // kosong = tidak ada halaman berikutnya
}

// Entries mengembalikan riwayat jurnal terbaru dulu, dengan cursor yang stabil walau ada jurnal baru.
func (l *Ledger) Entries(ctx context.Context, user uuid.UUID, f EntryFilter) (EntryPage, error) {
	if f.Limit <= 0 {
		f.Limit = 30
	}
	if f.Limit > 100 {
		f.Limit = 100
	}
	p := store.EntriesPageParams{UserID: user, Lim: int32(f.Limit + 1), FromDate: f.From, ToDate: f.To}
	if f.AccountID != uuid.Nil {
		p.AccountID = uuid.NullUUID{UUID: f.AccountID, Valid: true}
	}
	if f.Cursor != "" {
		date, created, id, err := decodeCursor(f.Cursor)
		if err != nil {
			return EntryPage{}, err
		}
		p.BeforeDate, p.BeforeCreated, p.BeforeID = &date, &created, uuid.NullUUID{UUID: id, Valid: true}
	}
	q := store.New(l.db)
	rows, err := q.EntriesPage(ctx, p)
	if err != nil {
		return EntryPage{}, mapErr(err)
	}
	page := EntryPage{}
	if len(rows) > f.Limit {
		rows = rows[:f.Limit]
		last := rows[len(rows)-1]
		page.NextCursor = encodeCursor(last.EntryDate, last.CreatedAt, last.ID)
	}
	ids := make([]uuid.UUID, len(rows))
	byID := make(map[uuid.UUID]int, len(rows))
	page.Entries = make([]Entry, len(rows))
	for i, r := range rows {
		ids[i], byID[r.ID] = r.ID, i
		page.Entries[i] = Entry{ID: r.ID, Date: r.EntryDate, Description: r.Description, Kind: EntryKind(r.Kind), ReversesID: r.ReversesID, ReversedBy: r.ReversedBy}
	}
	if len(ids) == 0 {
		return page, nil
	}
	ps, err := q.PostingsForEntries(ctx, ids)
	if err != nil {
		return EntryPage{}, mapErr(err)
	}
	for _, r := range ps {
		e := &page.Entries[byID[r.EntryID]]
		e.Postings = append(e.Postings, EntryPosting{
			AccountID: r.AccountID, AccountName: r.AccountName, AccountType: AccountType(r.AccountType),
			Subtype: r.Subtype, Currency: r.Currency, Amount: r.Amount,
		})
	}
	return page, nil
}

func encodeCursor(date, created time.Time, id uuid.UUID) string {
	raw := date.Format(time.DateOnly) + "|" + created.UTC().Format(time.RFC3339Nano) + "|" + id.String()
	return base64.RawURLEncoding.EncodeToString([]byte(raw))
}

func decodeCursor(c string) (time.Time, time.Time, uuid.UUID, error) {
	bad := fmt.Errorf("%w: cursor tidak valid", ErrInvalidEntry)
	raw, err := base64.RawURLEncoding.DecodeString(c)
	if err != nil {
		return time.Time{}, time.Time{}, uuid.Nil, bad
	}
	parts := strings.Split(string(raw), "|")
	if len(parts) != 3 {
		return time.Time{}, time.Time{}, uuid.Nil, bad
	}
	date, err1 := time.Parse(time.DateOnly, parts[0])
	created, err2 := time.Parse(time.RFC3339Nano, parts[1])
	id, err3 := uuid.Parse(parts[2])
	if err1 != nil || err2 != nil || err3 != nil {
		return time.Time{}, time.Time{}, uuid.Nil, bad
	}
	return date, created, id, nil
}

// Reverse membuat jurnal balik untuk entryID: semua posting dibalik tanda, begitu juga cerminnya
// di buku amplop (uang kembali ke amplop asal). Jurnal asli tidak disentuh.
func (l *Ledger) Reverse(ctx context.Context, user, entryID uuid.UUID, date time.Time, idempotencyKey string) (uuid.UUID, error) {
	var id uuid.UUID
	err := platform.InTx(ctx, l.db, func(tx pgx.Tx) error {
		q := store.New(tx)
		var key *string
		if idempotencyKey != "" {
			key = &idempotencyKey
			existing, err := q.JournalEntryByKey(ctx, store.JournalEntryByKeyParams{UserID: user, IdempotencyKey: key})
			if err == nil {
				id = existing
				return nil
			}
			if !errors.Is(err, pgx.ErrNoRows) {
				return err
			}
		}
		h, err := q.EntryHeader(ctx, entryID)
		if errors.Is(err, pgx.ErrNoRows) || (err == nil && h.UserID != user) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		if EntryKind(h.Kind) == KindReversal {
			return fmt.Errorf("%w: jurnal balik tidak bisa dibalik lagi", ErrInvalidEntry)
		}
		ps, err := q.PostingsForEntries(ctx, []uuid.UUID{entryID})
		if err != nil {
			return err
		}
		id, err = q.InsertReversalEntry(ctx, store.InsertReversalEntryParams{
			UserID: user, EntryDate: date, Description: "Koreksi: " + h.Description,
			ReversesID: uuid.NullUUID{UUID: entryID, Valid: true}, IdempotencyKey: key,
		})
		if err != nil {
			return err
		}
		onBudget := decimal.Zero
		for _, p := range ps {
			if err := q.InsertPosting(ctx, store.InsertPostingParams{EntryID: id, AccountID: p.AccountID, Currency: p.Currency, Amount: p.Amount.Neg()}); err != nil {
				return err
			}
			acc, err := q.AccountForPosting(ctx, p.AccountID)
			if err != nil {
				return err
			}
			if acc.OnBudget {
				onBudget = onBudget.Sub(p.Amount)
			}
		}
		if onBudget.IsZero() {
			return nil
		}
		env, err := q.MirrorEnvelope(ctx, uuid.NullUUID{UUID: entryID, Valid: true})
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		return mirrorTo(ctx, q, user, id, date, onBudget, env)
	})
	if isUniqueViolation(err, "journal_entries_reverses_id_key") {
		return uuid.Nil, ErrAlreadyReversed
	}
	return id, mapErr(err)
}

// AccountBalance adalah saldo natural satu akun aset/utang pada satu tanggal.
type AccountBalance struct {
	AccountID uuid.UUID
	Type      AccountType
	Subtype   string
	Currency  string
	Balance   decimal.Decimal
}

// BalancesAt mengembalikan saldo natural akun aset & utang pada tiap tanggal (untuk seri kekayaan bersih).
func (l *Ledger) BalancesAt(ctx context.Context, user uuid.UUID, dates []time.Time) (map[time.Time][]AccountBalance, error) {
	rows, err := store.New(l.db).BalancesAt(ctx, store.BalancesAtParams{UserID: user, Dates: dates})
	if err != nil {
		return nil, mapErr(err)
	}
	out := make(map[time.Time][]AccountBalance, len(dates))
	for _, r := range rows {
		t := AccountType(r.Type)
		bal := r.Balance
		if t == Liability {
			bal = bal.Neg()
		}
		d := r.AsOf.UTC()
		out[d] = append(out[d], AccountBalance{AccountID: r.AccountID, Type: t, Subtype: r.Subtype, Currency: r.Currency, Balance: bal})
	}
	return out, nil
}

// Flow adalah total arus satu akun pendapatan/beban dalam rentang tanggal, dalam saldo natural
// (pendapatan dan beban sama-sama positif).
type Flow struct {
	AccountID uuid.UUID
	Name      string
	Type      AccountType
	Subtype   string
	Currency  string
	Amount    decimal.Decimal
}

// Flows menjumlahkan pendapatan & beban dari jurnal normal dan jurnal balik (tanpa revaluasi dan saldo awal).
func (l *Ledger) Flows(ctx context.Context, user uuid.UUID, from, to time.Time) ([]Flow, error) {
	rows, err := store.New(l.db).Flows(ctx, store.FlowsParams{UserID: user, FromDate: from, ToDate: to})
	if err != nil {
		return nil, mapErr(err)
	}
	out := make([]Flow, 0, len(rows))
	for _, r := range rows {
		t := AccountType(r.Type)
		amt := r.Amount
		if t == Income {
			amt = amt.Neg()
		}
		if amt.IsZero() {
			continue
		}
		out = append(out, Flow{AccountID: r.ID, Name: r.Name, Type: t, Subtype: r.Subtype, Currency: r.Currency, Amount: amt})
	}
	return out, nil
}
