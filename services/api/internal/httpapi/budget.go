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
		CreatedAt: run.CreatedAt, Replayed: run.Replayed,
	}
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
	pv, err := s.Budget.Preview(r.Context(), user, id, income, date)
	if errors.Is(err, budget.ErrInvalidRule) && income == nil && date == nil && pv.LastIncomeDate == nil {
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
	run, err := s.Budget.Run(r.Context(), user, id, req.TriggerRef)
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toRuleRun(run))
}
