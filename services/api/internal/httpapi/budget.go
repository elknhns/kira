package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	openapi_types "github.com/oapi-codegen/runtime/types"
	"github.com/shopspring/decimal"

	"kira/services/api/internal/budget"
	"kira/services/api/internal/ledger"
	"kira/services/api/internal/profile"
)

// errDemoReadOnly: akun demo boleh membaca, dry-run, dan simulasi, tapi tidak menulis.
var errDemoReadOnly = errors.New("akun demo hanya-baca")

func (s *server) listEnvelopes(w http.ResponseWriter, r *http.Request) {
	month := s.today()
	if v := r.URL.Query().Get("month"); v != "" {
		m, err := time.Parse("2006-01", v)
		if err != nil {
			writeError(w, r, fmt.Errorf("%w: month harus YYYY-MM", errBadParam))
			return
		}
		month = m
	}
	v, err := s.Budget.Envelopes(r.Context(), userFrom(r), month)
	if err != nil {
		writeError(w, r, err)
		return
	}
	out := EnvelopeMonthView{
		Month: openapi_types.Date{Time: v.Month}, UnassignedId: v.UnassignedID, Unassigned: v.Unassigned.StringFixed(4),
		OnBudgetTotal: v.OnBudgetTotal.StringFixed(4), Envelopes: make([]EnvelopeMonth, 0, len(v.Envelopes)),
	}
	total := decimal.Zero
	for _, e := range v.Envelopes {
		total = total.Add(e.Balance)
		em := EnvelopeMonth{
			Id: e.ID, Name: e.Name, Kind: EnvelopeKind(e.Kind), Balance: e.Balance.StringFixed(4),
			Budgeted: e.Budgeted.StringFixed(4), Activity: e.Activity.StringFixed(4),
		}
		if e.Budgeted.IsPositive() {
			spent := decimal.Max(e.Activity.Neg(), decimal.Zero)
			used := spent.DivRound(e.Budgeted, 4).StringFixed(4)
			em.Used = &used
		}
		out.Envelopes = append(out.Envelopes, em)
	}
	out.EnvelopesTotal = total.StringFixed(4)
	writeJSON(w, http.StatusOK, out)
}

// names mengembalikan nama amplop & akun pendapatan user untuk melengkapi respons aturan.
func (s *server) names(ctx context.Context, user uuid.UUID) (map[uuid.UUID]ledger.Envelope, map[uuid.UUID]string, error) {
	envs, err := s.Ledger.Envelopes(ctx, user)
	if err != nil {
		return nil, nil, err
	}
	accs, err := s.Ledger.Accounts(ctx, user, ledger.Income)
	if err != nil {
		return nil, nil, err
	}
	em := make(map[uuid.UUID]ledger.Envelope, len(envs))
	for _, e := range envs {
		em[e.ID] = e
	}
	am := make(map[uuid.UUID]string, len(accs))
	for _, a := range accs {
		am[a.ID] = a.Name
	}
	return em, am, nil
}

func toRuleRun(run budget.Run) RuleRun {
	return RuleRun{
		Id: run.ID, TriggerRef: run.TriggerRef, Status: RuleRunStatus(run.Status), Date: openapi_types.Date{Time: run.Date},
		Income: run.Income.StringFixed(4), Allocated: run.Allocated.StringFixed(4), Leftover: run.Leftover.StringFixed(4),
		CreatedAt: run.CreatedAt, Replayed: run.Replayed, Attempt: run.Attempt, RevertedAt: run.RevertedAt,
	}
}

// pendingWindow: gaji yang lebih lama dari ini tidak ditawarkan untuk dijalankan (lihat Budget.Pending).
const pendingWindow = 35

// toActions mengubah aksi dari body menjadi aksi budget; validasi isi (amplop, persen) di budget.
func toActions(in []RuleActionInput) ([]budget.Action, error) {
	if n := len(in); n < 1 || n > 20 {
		return nil, fmt.Errorf("%w: aksi 1–20", errBadParam)
	}
	out := make([]budget.Action, len(in))
	for i, a := range in {
		act := budget.Action{Type: budget.ActionType(a.Type)}
		if a.EnvelopeId != nil {
			act.Envelope = *a.EnvelopeId
		}
		if a.MonthOffset != nil {
			act.MonthOffset = *a.MonthOffset
		}
		if a.Amount != nil {
			v, err := parseMoney("amount", *a.Amount)
			if err != nil {
				return nil, err
			}
			act.Amount = v
		}
		if a.Pct != nil {
			v, err := parseMoney("pct", *a.Pct)
			if err != nil {
				return nil, err
			}
			act.Pct = v
		}
		out[i] = act
	}
	return out, nil
}

func ruleInput(r *http.Request) (string, uuid.UUID, []budget.Action, bool, error) {
	var req RuleInput
	if err := decodeBody(r, &req); err != nil {
		return "", uuid.Nil, nil, false, err
	}
	name, err := envelopeName(req.Name)
	if err != nil {
		return "", uuid.Nil, nil, false, fmt.Errorf("%w: nama aturan 1–40 karakter", errBadParam)
	}
	actions, err := toActions(req.Actions)
	return name, req.IncomeAccountId, actions, req.Enabled, err
}

func (s *server) createRule(w http.ResponseWriter, r *http.Request) {
	user, ok := s.writable(w, r)
	if !ok {
		return
	}
	name, account, actions, enabled, err := ruleInput(r)
	if err != nil {
		writeError(w, r, err)
		return
	}
	id, err := s.Budget.CreateRule(r.Context(), user, name, account, actions)
	if err == nil && !enabled {
		err = s.Budget.UpdateRule(r.Context(), user, id, name, account, actions, false)
	}
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, EnvelopeRef{Id: id})
}

func (s *server) updateRule(w http.ResponseWriter, r *http.Request) {
	user, ok := s.writable(w, r)
	if !ok {
		return
	}
	id, err := uuidParam(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, r, err)
		return
	}
	name, account, actions, enabled, err := ruleInput(r)
	if err != nil {
		writeError(w, r, err)
		return
	}
	if err := s.Budget.UpdateRule(r.Context(), user, id, name, account, actions, enabled); err != nil {
		writeError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *server) undoRuleRun(w http.ResponseWriter, r *http.Request) {
	user, ok := s.writable(w, r)
	if !ok {
		return
	}
	id, err := uuidParam(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, r, err)
		return
	}
	runID, err := uuidParam(chi.URLParam(r, "run_id"))
	if err != nil {
		writeError(w, r, err)
		return
	}
	run, err := s.Budget.Undo(r.Context(), user, id, runID, s.today())
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toRuleRun(run))
}

func (s *server) listRules(w http.ResponseWriter, r *http.Request) {
	user := userFrom(r)
	rules, err := s.Budget.Rules(r.Context(), user)
	if err != nil {
		writeError(w, r, err)
		return
	}
	envs, accs, err := s.names(r.Context(), user)
	if err != nil {
		writeError(w, r, err)
		return
	}
	out := RuleList{Rules: make([]Rule, 0, len(rules))}
	for _, rule := range rules {
		rr := Rule{
			Id: rule.ID, Name: rule.Name, IncomeAccountId: rule.IncomeAccount, IncomeAccountName: accs[rule.IncomeAccount],
			Enabled: rule.Enabled, Actions: make([]RuleAction, 0, len(rule.Actions)), Runs: make([]RuleRun, 0, len(rule.Runs)),
			Pending: []PendingIncome{},
		}
		pending, err := s.Budget.Pending(r.Context(), user, rule, s.today().AddDate(0, 0, -pendingWindow))
		if err != nil {
			writeError(w, r, err)
			return
		}
		for _, p := range pending {
			rr.Pending = append(rr.Pending, PendingIncome{EntryId: p.EntryID, Date: openapi_types.Date{Time: p.Date}, Amount: p.Amount.StringFixed(4)})
		}
		for _, a := range rule.Actions {
			ra := RuleAction{Type: RuleActionType(a.Type)}
			switch a.Type {
			case budget.FundBudgets:
				ra.MonthOffset = &a.MonthOffset
			default:
				env, name := a.Envelope, envs[a.Envelope].Name
				ra.EnvelopeId, ra.EnvelopeName = &env, &name
				if a.Type == budget.AllocateFixed {
					amt := a.Amount.StringFixed(4)
					ra.Amount = &amt
				} else {
					pct, frac := a.Pct.String(), a.Pct.Div(decimal.NewFromInt(100)).StringFixed(4)
					ra.Pct, ra.Fraction = &pct, &frac
				}
			}
			rr.Actions = append(rr.Actions, ra)
		}
		for _, run := range rule.Runs {
			rr.Runs = append(rr.Runs, toRuleRun(run))
		}
		out.Rules = append(out.Rules, rr)
	}
	writeJSON(w, http.StatusOK, out)
}

// decodeBody membaca body JSON opsional; body kosong = nilai nol.
func decodeBody(r *http.Request, v any) error { return decodeBodyMax(r, v, 1<<16) }

func decodeBodyMax(r *http.Request, v any, limit int64) error {
	dec := json.NewDecoder(http.MaxBytesReader(nil, r.Body, limit))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil && !errors.Is(err, io.EOF) {
		return fmt.Errorf("%w: body JSON tidak valid", errBadParam)
	}
	return nil
}

func (s *server) previewRule(w http.ResponseWriter, r *http.Request) {
	user := userFrom(r)
	id, err := uuidParam(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, r, err)
		return
	}
	var req RulePreviewRequest
	if err := decodeBody(r, &req); err != nil {
		writeError(w, r, err)
		return
	}
	var income *decimal.Decimal
	var date *time.Time
	if req.Income != nil {
		v, err := decimal.NewFromString(*req.Income)
		if err != nil {
			writeError(w, r, fmt.Errorf("%w: income bukan nominal", errBadParam))
			return
		}
		income = &v
	}
	if req.Date != nil {
		date = &req.Date.Time
	}
	var pv budget.Preview
	if req.TriggerRef != nil {
		if income != nil || date != nil {
			writeError(w, r, fmt.Errorf("%w: trigger_ref tidak bisa bersama income/date", errBadParam))
			return
		}
		pv, err = s.Budget.PreviewEntry(r.Context(), user, id, *req.TriggerRef)
	} else {
		pv, err = s.Budget.Preview(r.Context(), user, id, income, date)
	}
	if errors.Is(err, budget.ErrInvalidRule) && req.TriggerRef == nil && income == nil && date == nil && pv.LastIncomeDate == nil {
		// User baru belum punya jurnal gaji: pakai gaji & tanggal gajian dari wizard onboarding.
		if st, serr := s.Profile.Settings(r.Context(), user); serr == nil && st.ExpectedIncome != nil && st.PaydayDay != nil {
			payday := profile.NextPayday(*st.PaydayDay, s.today())
			pv, err = s.Budget.Preview(r.Context(), user, id, st.ExpectedIncome, &payday)
		}
	}
	if err != nil {
		writeError(w, r, err)
		return
	}
	envs, _, err := s.names(r.Context(), user)
	if err != nil {
		writeError(w, r, err)
		return
	}
	out := RulePreview{
		RuleId: id, Basis: RulePreviewBasis(pv.Basis), Income: pv.Income.StringFixed(4), Date: openapi_types.Date{Time: pv.Date},
		Allocated: pv.Allocated.StringFixed(4), Leftover: pv.Leftover.StringFixed(4), Short: pv.Short().StringFixed(4),
		Lines: make([]RulePreviewLine, 0, len(pv.Lines)),
	}
	if pv.LastIncomeDate != nil {
		out.LastIncomeDate = &openapi_types.Date{Time: *pv.LastIncomeDate}
	}
	for _, l := range pv.Lines {
		e := envs[l.Envelope]
		out.Lines = append(out.Lines, RulePreviewLine{
			EnvelopeId: l.Envelope, EnvelopeName: e.Name, Kind: EnvelopeKind(e.Kind), Source: RuleActionType(l.Source),
			Requested: l.Requested.StringFixed(4), Amount: l.Amount.StringFixed(4),
		})
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *server) runRule(w http.ResponseWriter, r *http.Request) {
	user := userFrom(r)
	if user == s.DemoUserID {
		writeError(w, r, errDemoReadOnly)
		return
	}
	id, err := uuidParam(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, r, err)
		return
	}
	var req RuleRunRequest
	if err := decodeBody(r, &req); err != nil {
		writeError(w, r, err)
		return
	}
	if req.TriggerRef == uuid.Nil {
		writeError(w, r, fmt.Errorf("%w: trigger_ref wajib diisi", errBadParam))
		return
	}
	run := s.Budget.Run
	if req.Skip != nil && *req.Skip {
		run = s.Budget.Skip
	}
	result, err := run(r.Context(), user, id, req.TriggerRef)
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toRuleRun(result))
}
