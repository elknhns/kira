package budget

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/shopspring/decimal"

	"kira/services/api/internal/budget/store"
	"kira/services/api/internal/ledger"
)

// TriggerIncomePosted: aturan dipicu oleh jurnal pendapatan di satu akun income (mis. Gaji).
const TriggerIncomePosted = "income_posted"

type triggerCfg struct {
	IncomeAccountID uuid.UUID `json:"income_account_id"`
}

type Rule struct {
	ID            uuid.UUID
	Name          string
	IncomeAccount uuid.UUID
	Actions       []Action
	Enabled       bool
	Runs          []Run // terbaru dulu (maksimal 6)
}

// Run adalah satu eksekusi aturan untuk satu jurnal pemicu.
type Run struct {
	ID         uuid.UUID
	TriggerRef string // id jurnal gaji
	Status     string // posted | skipped
	Date       time.Time
	Income     decimal.Decimal
	Allocated  decimal.Decimal
	Leftover   decimal.Decimal
	CreatedAt  time.Time
	Replayed   bool // true: run ini sudah ada sebelumnya, tidak ada yang ditulis ulang
}

// runResult disimpan di budget.rule_runs.result.
type runResult struct {
	Income    decimal.Decimal `json:"income"`
	Date      string          `json:"date"`
	Allocated decimal.Decimal `json:"allocated"`
	Leftover  decimal.Decimal `json:"leftover"`
	Lines     []resultLine    `json:"lines"`
}

type resultLine struct {
	Envelope  uuid.UUID       `json:"envelope_id"`
	Source    ActionType      `json:"source"`
	Requested decimal.Decimal `json:"requested"`
	Amount    decimal.Decimal `json:"amount"`
}

// CreateRule membuat aturan gajian untuk akun income milik user.
func (b *Budget) CreateRule(ctx context.Context, user uuid.UUID, name string, incomeAccount uuid.UUID, actions []Action) (uuid.UUID, error) {
	if name == "" {
		return uuid.Nil, fmt.Errorf("%w: nama wajib diisi", ErrInvalidRule)
	}
	if err := b.checkIncomeAccount(ctx, user, incomeAccount); err != nil {
		return uuid.Nil, err
	}
	kinds, err := b.envelopeKinds(ctx, user)
	if err != nil {
		return uuid.Nil, err
	}
	if err := validate(actions, kinds); err != nil {
		return uuid.Nil, err
	}
	cfg, _ := json.Marshal(triggerCfg{IncomeAccountID: incomeAccount})
	acts, err := json.Marshal(actions)
	if err != nil {
		return uuid.Nil, err
	}
	return b.q.InsertRule(ctx, store.InsertRuleParams{UserID: user, Name: name, TriggerType: TriggerIncomePosted, TriggerCfg: cfg, Actions: acts})
}

func (b *Budget) checkIncomeAccount(ctx context.Context, user, account uuid.UUID) error {
	accs, err := b.ledger.Accounts(ctx, user, ledger.Income)
	if err != nil {
		return err
	}
	for _, a := range accs {
		if a.ID == account {
			return nil
		}
	}
	return ledger.ErrNotFound
}

func (b *Budget) envelopeKinds(ctx context.Context, user uuid.UUID) (map[uuid.UUID]ledger.EnvelopeKind, error) {
	envs, err := b.ledger.Envelopes(ctx, user)
	if err != nil {
		return nil, err
	}
	out := make(map[uuid.UUID]ledger.EnvelopeKind, len(envs))
	for _, e := range envs {
		out[e.ID] = e.Kind
	}
	return out, nil
}

func decodeRule(id uuid.UUID, name string, cfgRaw, actsRaw []byte, enabled bool) (Rule, error) {
	r := Rule{ID: id, Name: name, Enabled: enabled}
	var cfg triggerCfg
	if err := json.Unmarshal(cfgRaw, &cfg); err != nil {
		return r, err
	}
	r.IncomeAccount = cfg.IncomeAccountID
	return r, json.Unmarshal(actsRaw, &r.Actions)
}

// Rules mengembalikan aturan user beserta riwayat run terbarunya.
func (b *Budget) Rules(ctx context.Context, user uuid.UUID) ([]Rule, error) {
	rows, err := b.q.RulesForUser(ctx, user)
	if err != nil {
		return nil, err
	}
	out := make([]Rule, 0, len(rows))
	for _, row := range rows {
		r, err := decodeRule(row.ID, row.Name, row.TriggerCfg, row.Actions, row.Enabled)
		if err != nil {
			return nil, err
		}
		runs, err := b.q.RecentRuleRuns(ctx, store.RecentRuleRunsParams{RuleID: r.ID, RowLimit: 6})
		if err != nil {
			return nil, err
		}
		for _, rr := range runs {
			run, err := toRun(rr.ID, rr.TriggerRef, rr.Status, rr.Result, rr.CreatedAt)
			if err != nil {
				return nil, err
			}
			r.Runs = append(r.Runs, run)
		}
		out = append(out, r)
	}
	return out, nil
}

func (b *Budget) rule(ctx context.Context, user, id uuid.UUID) (Rule, error) {
	row, err := b.q.RuleByID(ctx, store.RuleByIDParams{ID: id, UserID: user})
	if errors.Is(err, pgx.ErrNoRows) {
		return Rule{}, ledger.ErrNotFound
	}
	if err != nil {
		return Rule{}, err
	}
	return decodeRule(row.ID, row.Name, row.TriggerCfg, row.Actions, row.Enabled)
}

func toRun(id uuid.UUID, ref, status string, raw []byte, created time.Time) (Run, error) {
	var res runResult
	if err := json.Unmarshal(raw, &res); err != nil {
		return Run{}, err
	}
	date, err := time.Parse(time.DateOnly, res.Date)
	if err != nil {
		return Run{}, err
	}
	return Run{ID: id, TriggerRef: ref, Status: status, Date: date, Income: res.Income, Allocated: res.Allocated, Leftover: res.Leftover, CreatedAt: created}, nil
}

// incomeEvent adalah satu jurnal pendapatan di akun pemicu.
type incomeEvent struct {
	EntryID uuid.UUID
	Date    time.Time
	Amount  decimal.Decimal
}

// incomes mengembalikan jurnal pendapatan terbaru di akun pemicu (yang sudah dibalik dilewati).
func (b *Budget) incomes(ctx context.Context, user, account uuid.UUID) ([]incomeEvent, error) {
	page, err := b.ledger.Entries(ctx, user, ledger.EntryFilter{AccountID: account, Limit: 24})
	if err != nil {
		return nil, err
	}
	var out []incomeEvent
	for _, e := range page.Entries {
		if e.ReversedBy.Valid || e.Kind == ledger.KindReversal {
			continue
		}
		amt := decimal.Zero
		for _, p := range e.Postings {
			if p.AccountID == account {
				amt = amt.Sub(p.Amount) // pendapatan dicatat sebagai kredit (negatif)
			}
		}
		if amt.IsPositive() {
			out = append(out, incomeEvent{EntryID: e.ID, Date: e.Date, Amount: amt})
		}
	}
	return out, nil
}

// planner menyiapkan fungsi budgetsFor untuk MakePlan: budget amplop spending di bulan
// gajian + offset, urut seperti tampilan amplop.
func (b *Budget) planner(ctx context.Context, user uuid.UUID, payday time.Time) (func(int) []BudgetLine, error) {
	envs, err := b.ledger.Envelopes(ctx, user)
	if err != nil {
		return nil, err
	}
	cache := map[int][]BudgetLine{}
	var loadErr error
	fn := func(offset int) []BudgetLine {
		if lines, ok := cache[offset]; ok {
			return lines
		}
		budgets, err := b.budgets(ctx, user, monthStart(payday).AddDate(0, offset, 0))
		if err != nil {
			loadErr = err
			return nil
		}
		var lines []BudgetLine
		for _, e := range envs { // ledger.Envelopes sudah urut sort_order
			if e.Kind == ledger.EnvelopeSpending && budgets[e.ID].IsPositive() {
				lines = append(lines, BudgetLine{Envelope: e.ID, Amount: budgets[e.ID]})
			}
		}
		cache[offset] = lines
		return lines
	}
	// Muat di depan supaya error database tidak tertelan di dalam MakePlan.
	for _, offset := range []int{0, 1} {
		fn(offset)
	}
	return fn, loadErr
}

// PreviewBasis menjelaskan dari mana nominal gaji dry-run berasal.
type PreviewBasis string

const (
	BasisNextPayday PreviewBasis = "next_payday" // gaji terakhir, digeser satu bulan
	BasisCustom     PreviewBasis = "custom"      // nominal/tanggal dari pemanggil
)

type Preview struct {
	Plan
	Basis PreviewBasis
	// LastIncome: jurnal gaji terakhir di akun pemicu (nil kalau belum pernah ada).
	LastIncomeDate *time.Time
}

// Preview adalah dry-run: menghitung pembagian tanpa menulis apa pun. Tanpa income/date,
// yang dihitung adalah gajian berikutnya (nominal gaji terakhir, satu bulan setelahnya).
func (b *Budget) Preview(ctx context.Context, user, ruleID uuid.UUID, income *decimal.Decimal, date *time.Time) (Preview, error) {
	r, err := b.rule(ctx, user, ruleID)
	if err != nil {
		return Preview{}, err
	}
	pv := Preview{Basis: BasisCustom}
	evs, err := b.incomes(ctx, user, r.IncomeAccount)
	if err != nil {
		return pv, err
	}
	var amt decimal.Decimal
	var payday time.Time
	if len(evs) > 0 {
		last := evs[0]
		pv.LastIncomeDate = &last.Date
		amt, payday = last.Amount, last.Date.AddDate(0, 1, 0)
		pv.Basis = BasisNextPayday
	}
	if income != nil {
		amt, pv.Basis = *income, BasisCustom
	}
	if date != nil {
		payday, pv.Basis = *date, BasisCustom
	}
	if !amt.IsPositive() || payday.IsZero() {
		return pv, fmt.Errorf("%w: belum ada gaji tercatat; isi nominal dan tanggal", ErrInvalidRule)
	}
	budgetsFor, err := b.planner(ctx, user, payday)
	if err != nil {
		return pv, err
	}
	pv.Plan = MakePlan(amt, payday, r.Actions, budgetsFor)
	return pv, nil
}

// Run menjalankan aturan untuk satu jurnal gaji (trigger_ref = id jurnal). Idempoten:
// pemanggilan kedua untuk jurnal yang sama mengembalikan run yang sudah ada (Replayed)
// tanpa menulis apa pun. Alokasi ledger memakai idempotency key yang sama, jadi run yang
// terputus di tengah aman diulang.
func (b *Budget) Run(ctx context.Context, user, ruleID, entryID uuid.UUID) (Run, error) {
	r, err := b.rule(ctx, user, ruleID)
	if err != nil {
		return Run{}, err
	}
	ref := entryID.String()
	if existing, err := b.q.RuleRunByRef(ctx, store.RuleRunByRefParams{RuleID: r.ID, TriggerRef: ref}); err == nil {
		run, err := toRun(existing.ID, existing.TriggerRef, existing.Status, existing.Result, existing.CreatedAt)
		run.Replayed = true
		return run, err
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return Run{}, err
	}
	if !r.Enabled {
		return Run{}, fmt.Errorf("%w: aturan nonaktif", ErrInvalidRule)
	}

	evs, err := b.incomes(ctx, user, r.IncomeAccount)
	if err != nil {
		return Run{}, err
	}
	var ev *incomeEvent
	for i := range evs {
		if evs[i].EntryID == entryID {
			ev = &evs[i]
			break
		}
	}
	if ev == nil {
		return Run{}, ErrTriggerNotFound
	}
	budgetsFor, err := b.planner(ctx, user, ev.Date)
	if err != nil {
		return Run{}, err
	}
	plan := MakePlan(ev.Amount, ev.Date, r.Actions, budgetsFor)

	status := "skipped"
	var allocID uuid.NullUUID
	if plan.Allocated.IsPositive() {
		allocs := make([]ledger.Allocation, 0, len(plan.Lines))
		for _, l := range plan.Lines {
			if l.Amount.IsPositive() {
				allocs = append(allocs, ledger.Allocation{Envelope: l.Envelope, Amount: l.Amount})
			}
		}
		id, err := b.ledger.AllocateFromUnassigned(ctx, user, ev.Date, "rule:"+r.ID.String()+":"+ref, allocs)
		if err != nil {
			return Run{}, err
		}
		status, allocID = "posted", uuid.NullUUID{UUID: id, Valid: true}
	}

	res := runResult{Income: plan.Income, Date: ev.Date.Format(time.DateOnly), Allocated: plan.Allocated, Leftover: plan.Leftover, Lines: make([]resultLine, len(plan.Lines))}
	for i, l := range plan.Lines {
		res.Lines[i] = resultLine{Envelope: l.Envelope, Source: l.Source, Requested: l.Requested, Amount: l.Amount}
	}
	raw, err := json.Marshal(res)
	if err != nil {
		return Run{}, err
	}
	row, err := b.q.InsertRuleRun(ctx, store.InsertRuleRunParams{RuleID: r.ID, TriggerRef: ref, AllocationEntryID: allocID, Status: status, Result: raw})
	if errors.Is(err, pgx.ErrNoRows) {
		// Run lain untuk jurnal yang sama menang duluan; alokasinya sama karena idempotency key ledger.
		return b.Run(ctx, user, ruleID, entryID)
	}
	if err != nil {
		return Run{}, err
	}
	return toRun(row.ID, row.TriggerRef, row.Status, row.Result, row.CreatedAt)
}
