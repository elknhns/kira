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
	Attempt    int    // 1, lalu 2, 3… setelah run sebelumnya dibatalkan
	Status     string // posted | skipped
	Date       time.Time
	Income     decimal.Decimal
	Allocated  decimal.Decimal
	Leftover   decimal.Decimal
	Lines      []Line
	CreatedAt  time.Time
	RevertedAt *time.Time // terisi: alokasinya sudah dibalik (Undo)
	Replayed   bool       // true: run ini sudah ada sebelumnya, tidak ada yang ditulis ulang
	allocation uuid.NullUUID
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

// UpdateRule mengganti nama, akun pemicu, aksi, dan status aktif aturan. Run lama tidak
// berubah (hasilnya disimpan per run); hanya run berikutnya yang memakai aksi baru.
func (b *Budget) UpdateRule(ctx context.Context, user, id uuid.UUID, name string, incomeAccount uuid.UUID, actions []Action, enabled bool) error {
	if name == "" {
		return fmt.Errorf("%w: nama wajib diisi", ErrInvalidRule)
	}
	if err := b.checkIncomeAccount(ctx, user, incomeAccount); err != nil {
		return err
	}
	kinds, err := b.envelopeKinds(ctx, user)
	if err != nil {
		return err
	}
	if err := validate(actions, kinds); err != nil {
		return err
	}
	cfg, _ := json.Marshal(triggerCfg{IncomeAccountID: incomeAccount})
	acts, err := json.Marshal(actions)
	if err != nil {
		return err
	}
	n, err := b.q.UpdateRule(ctx, store.UpdateRuleParams{ID: id, UserID: user, Name: name, TriggerCfg: cfg, Actions: acts, Enabled: enabled})
	if err != nil {
		return err
	}
	if n == 0 {
		return ledger.ErrNotFound
	}
	return nil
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
			run, err := toRun(runRow(rr))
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

// runRow adalah bentuk bersama baris rule_runs dari semua query (field identik).
type runRow = store.ActiveRuleRunRow

func toRun(r runRow) (Run, error) {
	var res runResult
	if err := json.Unmarshal(r.Result, &res); err != nil {
		return Run{}, err
	}
	date, err := time.Parse(time.DateOnly, res.Date)
	if err != nil {
		return Run{}, err
	}
	run := Run{
		ID: r.ID, TriggerRef: r.TriggerRef, Attempt: int(r.Attempt), Status: r.Status, Date: date,
		Income: res.Income, Allocated: res.Allocated, Leftover: res.Leftover, CreatedAt: r.CreatedAt,
		RevertedAt: r.RevertedAt, allocation: r.AllocationEntryID, Lines: make([]Line, len(res.Lines)),
	}
	for i, l := range res.Lines {
		run.Lines[i] = Line{Envelope: l.Envelope, Source: l.Source, Requested: l.Requested, Amount: l.Amount}
	}
	return run, nil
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
	BasisRecorded   PreviewBasis = "recorded"    // satu jurnal gaji yang sudah tercatat (PreviewEntry)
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

// incomeFor mencari jurnal gaji entryID di akun pemicu aturan.
func (b *Budget) incomeFor(ctx context.Context, user uuid.UUID, r Rule, entryID uuid.UUID) (incomeEvent, error) {
	evs, err := b.incomes(ctx, user, r.IncomeAccount)
	if err != nil {
		return incomeEvent{}, err
	}
	for _, ev := range evs {
		if ev.EntryID == entryID {
			return ev, nil
		}
	}
	return incomeEvent{}, ErrTriggerNotFound
}

// PreviewEntry adalah dry-run untuk satu jurnal gaji yang sudah tercatat: hasilnya persis
// yang akan ditulis Run untuk jurnal yang sama (selama budget & aturan tidak berubah).
func (b *Budget) PreviewEntry(ctx context.Context, user, ruleID, entryID uuid.UUID) (Preview, error) {
	r, err := b.rule(ctx, user, ruleID)
	if err != nil {
		return Preview{}, err
	}
	ev, err := b.incomeFor(ctx, user, r, entryID)
	if err != nil {
		return Preview{}, err
	}
	budgetsFor, err := b.planner(ctx, user, ev.Date)
	if err != nil {
		return Preview{}, err
	}
	return Preview{Plan: MakePlan(ev.Amount, ev.Date, r.Actions, budgetsFor), Basis: BasisRecorded, LastIncomeDate: &ev.Date}, nil
}

// Pending mengembalikan gaji di akun pemicu sejak `since` yang belum punya run aktif, terbaru
// dulu. Gaji yang lebih lama (mis. dari impor mutasi berbulan-bulan) sengaja tidak ditawarkan.
func (b *Budget) Pending(ctx context.Context, user uuid.UUID, r Rule, since time.Time) ([]Income, error) {
	if !r.Enabled {
		return nil, nil
	}
	evs, err := b.incomes(ctx, user, r.IncomeAccount)
	if err != nil {
		return nil, err
	}
	refs, err := b.q.ActiveRunRefs(ctx, r.ID)
	if err != nil {
		return nil, err
	}
	done := make(map[string]bool, len(refs))
	for _, ref := range refs {
		done[ref] = true
	}
	var out []Income
	for _, ev := range evs {
		if !ev.Date.Before(since) && !done[ev.EntryID.String()] {
			out = append(out, Income{EntryID: ev.EntryID, Date: ev.Date, Amount: ev.Amount})
		}
	}
	return out, nil
}

// Income adalah satu jurnal gaji di akun pemicu.
type Income struct {
	EntryID uuid.UUID
	Date    time.Time
	Amount  decimal.Decimal
}

// Run menjalankan aturan untuk satu jurnal gaji (trigger_ref = id jurnal). Idempoten:
// selama ada run aktif untuk jurnal itu, pemanggilan berikutnya mengembalikannya (Replayed)
// tanpa menulis apa pun. Setelah Undo, Run berikutnya menjadi attempt baru dengan
// idempotency key ledger yang baru juga, jadi run yang terputus di tengah tetap aman diulang.
func (b *Budget) Run(ctx context.Context, user, ruleID, entryID uuid.UUID) (Run, error) {
	return b.run(ctx, user, ruleID, entryID, false)
}

// Skip mencatat bahwa user memilih tidak membagi gaji ini (status skipped, tanpa alokasi),
// supaya tidak terus ditawarkan. Sama idempotennya dengan Run, dan bisa di-Undo.
func (b *Budget) Skip(ctx context.Context, user, ruleID, entryID uuid.UUID) (Run, error) {
	return b.run(ctx, user, ruleID, entryID, true)
}

func (b *Budget) run(ctx context.Context, user, ruleID, entryID uuid.UUID, skip bool) (Run, error) {
	r, err := b.rule(ctx, user, ruleID)
	if err != nil {
		return Run{}, err
	}
	ref := entryID.String()
	if existing, err := b.q.ActiveRuleRun(ctx, store.ActiveRuleRunParams{RuleID: r.ID, TriggerRef: ref}); err == nil {
		run, err := toRun(existing)
		run.Replayed = true
		return run, err
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return Run{}, err
	}
	if !r.Enabled {
		return Run{}, fmt.Errorf("%w: aturan nonaktif", ErrInvalidRule)
	}
	ev, err := b.incomeFor(ctx, user, r, entryID)
	if err != nil {
		return Run{}, err
	}
	last, err := b.q.LastAttempt(ctx, store.LastAttemptParams{RuleID: r.ID, TriggerRef: ref})
	if err != nil {
		return Run{}, err
	}
	attempt := last + 1
	budgetsFor, err := b.planner(ctx, user, ev.Date)
	if err != nil {
		return Run{}, err
	}
	plan := MakePlan(ev.Amount, ev.Date, r.Actions, budgetsFor)
	if skip {
		plan = Plan{Income: ev.Amount, Date: ev.Date, Lines: []Line{}, Leftover: ev.Amount}
	}

	status := "skipped"
	var allocID uuid.NullUUID
	if plan.Allocated.IsPositive() {
		allocs := make([]ledger.Allocation, 0, len(plan.Lines))
		for _, l := range plan.Lines {
			if l.Amount.IsPositive() {
				allocs = append(allocs, ledger.Allocation{Envelope: l.Envelope, Amount: l.Amount})
			}
		}
		key := "rule:" + r.ID.String() + ":" + ref
		if attempt > 1 {
			key = fmt.Sprintf("%s:%d", key, attempt)
		}
		id, err := b.ledger.AllocateFromUnassigned(ctx, user, ev.Date, key, allocs)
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
	row, err := b.q.InsertRuleRun(ctx, store.InsertRuleRunParams{RuleID: r.ID, TriggerRef: ref, Attempt: attempt, AllocationEntryID: allocID, Status: status, Result: raw})
	if errors.Is(err, pgx.ErrNoRows) {
		// Run lain untuk jurnal yang sama menang duluan; alokasinya sama karena idempotency key ledger.
		return b.run(ctx, user, ruleID, entryID, skip)
	}
	if err != nil {
		return Run{}, err
	}
	return toRun(runRow(row))
}

// Undo membatalkan satu run: alokasinya dibalik dengan jurnal amplop baru (riwayat tetap utuh)
// dan run ditandai dibatalkan, sehingga gaji yang sama boleh dijalankan lagi. Idempoten:
// membatalkan run yang sudah dibatalkan mengembalikannya apa adanya.
func (b *Budget) Undo(ctx context.Context, user, ruleID, runID uuid.UUID, today time.Time) (Run, error) {
	r, err := b.rule(ctx, user, ruleID)
	if err != nil {
		return Run{}, err
	}
	row, err := b.q.RuleRunByID(ctx, store.RuleRunByIDParams{ID: runID, RuleID: r.ID})
	if errors.Is(err, pgx.ErrNoRows) {
		return Run{}, ledger.ErrNotFound
	}
	if err != nil {
		return Run{}, err
	}
	run, err := toRun(runRow(row))
	if err != nil || run.RevertedAt != nil {
		return run, err
	}
	var reversal uuid.NullUUID
	if run.allocation.Valid {
		id, err := b.ledger.ReverseAllocation(ctx, user, run.allocation.UUID, today, "undo:"+run.ID.String())
		if err != nil {
			return Run{}, err
		}
		reversal = uuid.NullUUID{UUID: id, Valid: true}
	}
	marked, err := b.q.MarkRuleRunReverted(ctx, store.MarkRuleRunRevertedParams{ID: run.ID, ReversalEntryID: reversal})
	if errors.Is(err, pgx.ErrNoRows) {
		// Undo lain menang duluan; jurnal baliknya sama karena idempotency key ledger.
		return b.Undo(ctx, user, ruleID, runID, today)
	}
	if err != nil {
		return Run{}, err
	}
	return toRun(runRow(marked))
}
