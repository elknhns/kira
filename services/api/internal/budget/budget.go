// Package budget merencanakan uang: budget bulanan per amplop dan aturan gajian.
//
// Kartu modul
//
//   - Amplop dimiliki ledger; budget hanya memiliki *rencana* (schema budget):
//     envelope_budgets, rules, rule_runs. Semua penulisan uang lewat ledger
//     (AllocateFromUnassigned), jadi invarian kedua buku tetap dijaga ledger.
//   - Envelopes(month): amplop + saldo + budget bulan itu + arus riil bulan itu,
//     ditambah Belum dialokasikan dan total rekening on-budget (keduanya harus cocok).
//   - SetBudget: budget satu amplop spending/goal untuk satu bulan.
//   - CreateEnvelope (urutan paling bawah) dan ArchiveEnvelope (saldo nol & tidak dipakai
//     aturan: ErrEnvelopeInUse). Ganti nama, urutan, dan pindah dana langsung lewat ledger.
//   - Aturan gajian (trigger income_posted): CreateRule, UpdateRule, Rules (dengan riwayat
//     run), Pending (gaji sejak tanggal tertentu yang belum dijalankan), Preview/PreviewEntry
//     (dry-run, tanpa menulis apa pun) dan Run (idempoten per trigger_ref = id jurnal gaji).
//     Preview dan Run memakai fungsi yang sama (MakePlan), jadi hasilnya tidak bisa berbeda
//     untuk gaji yang sama. Run tidak pernah otomatis: user mengonfirmasi dari dry-run.
//   - Undo membalik alokasi run lewat ledger.ReverseAllocation (jurnal amplop baru, append-only)
//     dan menandai run reverted_at; gaji yang sama boleh di-Run lagi sebagai attempt berikutnya.
//     Satu run aktif per gaji dijaga indeks unik parsial rule_runs_one_active.
//   - Pembulatan: setiap alokasi dibulatkan ke bawah ke rupiah utuh; sisa pecahan dan
//     sisa yang tidak terbagi tetap di Belum dialokasikan.
//   - Error: ErrInvalidRule, ErrTriggerNotFound; ledger.ErrNotFound untuk amplop/aturan
//     milik user lain.
//
// Test: task test:api -- ./internal/budget/...
package budget

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shopspring/decimal"

	"kira/services/api/internal/budget/store"
	"kira/services/api/internal/ledger"
)

var (
	ErrInvalidRule     = errors.New("budget: aturan tidak valid")
	ErrTriggerNotFound = errors.New("budget: jurnal pemicu tidak ditemukan")
)

type Budget struct {
	q      *store.Queries
	ledger *ledger.Ledger
}

func New(db *pgxpool.Pool, l *ledger.Ledger) *Budget { return &Budget{q: store.New(db), ledger: l} }

// EnvelopeMonth adalah satu amplop dalam tampilan anggaran sebulan.
type EnvelopeMonth struct {
	ID       uuid.UUID
	Name     string
	Kind     ledger.EnvelopeKind
	Balance  decimal.Decimal // saldo saat ini (boleh negatif = jebol)
	Budgeted decimal.Decimal // rencana bulan itu (0 kalau tidak ada)
	Activity decimal.Decimal // arus riil bulan itu: negatif = terpakai
}

type MonthView struct {
	Month         time.Time // tanggal 1
	UnassignedID  uuid.UUID
	Unassigned    decimal.Decimal
	OnBudgetTotal decimal.Decimal // Σ saldo rekening on-budget = Belum dialokasikan + Σ amplop
	Envelopes     []EnvelopeMonth // spending & goal, urut sort_order
}

func monthStart(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, time.UTC)
}

// Envelopes mengembalikan tampilan anggaran untuk bulan yang memuat `month`.
func (b *Budget) Envelopes(ctx context.Context, user uuid.UUID, month time.Time) (MonthView, error) {
	m := monthStart(month)
	view := MonthView{Month: m, Envelopes: []EnvelopeMonth{}}
	envs, err := b.ledger.Envelopes(ctx, user)
	if err != nil {
		return view, err
	}
	budgets, err := b.budgets(ctx, user, m)
	if err != nil {
		return view, err
	}
	activity, err := b.ledger.EnvelopeActivity(ctx, user, m, m.AddDate(0, 1, 0))
	if err != nil {
		return view, err
	}
	accs, err := b.ledger.Accounts(ctx, user, ledger.Asset)
	if err != nil {
		return view, err
	}
	for _, a := range accs {
		if a.OnBudget {
			view.OnBudgetTotal = view.OnBudgetTotal.Add(a.Balance)
		}
	}
	for _, e := range envs {
		if e.Kind == ledger.EnvelopeUnassigned {
			view.UnassignedID, view.Unassigned = e.ID, e.Balance
			continue
		}
		view.Envelopes = append(view.Envelopes, EnvelopeMonth{
			ID: e.ID, Name: e.Name, Kind: e.Kind, Balance: e.Balance, Budgeted: budgets[e.ID], Activity: activity[e.ID],
		})
	}
	return view, nil
}

func (b *Budget) budgets(ctx context.Context, user uuid.UUID, month time.Time) (map[uuid.UUID]decimal.Decimal, error) {
	rows, err := b.q.BudgetsForMonth(ctx, store.BudgetsForMonthParams{UserID: user, Month: month})
	if err != nil {
		return nil, err
	}
	out := make(map[uuid.UUID]decimal.Decimal, len(rows))
	for _, r := range rows {
		out[r.EnvelopeID] = r.Budgeted
	}
	return out, nil
}

// SetBudget memasang rencana satu amplop (spending/goal milik user) untuk bulan yang memuat `month`.
func (b *Budget) SetBudget(ctx context.Context, user, envelope uuid.UUID, month time.Time, amount decimal.Decimal) error {
	if amount.IsNegative() {
		return ErrInvalidRule
	}
	if _, err := b.userEnvelope(ctx, user, envelope); err != nil {
		return err
	}
	return b.q.UpsertBudget(ctx, store.UpsertBudgetParams{EnvelopeID: envelope, Month: monthStart(month), Budgeted: amount})
}

// userEnvelope memastikan amplop milik user dan berjenis spending/goal.
func (b *Budget) userEnvelope(ctx context.Context, user, envelope uuid.UUID) (ledger.Envelope, error) {
	envs, err := b.ledger.Envelopes(ctx, user)
	if err != nil {
		return ledger.Envelope{}, err
	}
	for _, e := range envs {
		if e.ID == envelope && (e.Kind == ledger.EnvelopeSpending || e.Kind == ledger.EnvelopeGoal) {
			return e, nil
		}
	}
	return ledger.Envelope{}, ledger.ErrNotFound
}
