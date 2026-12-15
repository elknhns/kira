package httpapi

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	openapi_types "github.com/oapi-codegen/runtime/types"

	"kira/services/api/internal/credit"
	"kira/services/api/internal/ledger"
	"kira/services/api/internal/reports"
)

var (
	errBadParam = errors.New("parameter tidak valid")
	errNotFound = errors.New("tidak ditemukan")
)

func (s *server) today() time.Time {
	n := s.Now().UTC()
	return time.Date(n.Year(), n.Month(), n.Day(), 0, 0, 0, 0, time.UTC)
}

func intParam(r *http.Request, name string, def, lo, hi int) (int, error) {
	v := r.URL.Query().Get(name)
	if v == "" {
		return def, nil
	}
	n, err := strconv.Atoi(v)
	if err != nil || n < lo || n > hi {
		return 0, fmt.Errorf("%w: %s harus angka %d–%d", errBadParam, name, lo, hi)
	}
	return n, nil
}

// dateParam: "" = nil; selain itu wajib YYYY-MM-DD.
func dateParam(v, name string) (*time.Time, error) {
	if v == "" {
		return nil, nil
	}
	d, err := time.Parse(time.DateOnly, v)
	if err != nil {
		return nil, fmt.Errorf("%w: %s harus tanggal YYYY-MM-DD", errBadParam, name)
	}
	return &d, nil
}

func uuidParam(v string) (uuid.UUID, error) {
	id, err := uuid.Parse(v)
	if err != nil {
		return uuid.Nil, fmt.Errorf("%w: id bukan UUID", errBadParam)
	}
	return id, nil
}

func toAccount(a ledger.Account, t *credit.Terms) Account {
	acc := Account{
		Id: a.ID, Name: a.Name, Type: AccountType(a.Type), Subtype: a.Subtype,
		Currency: Currency(a.Currency), OnBudget: a.OnBudget, Balance: a.Balance.StringFixed(4),
	}
	if t != nil {
		acc.Credit = &CreditTerms{
			Limit: t.Limit.StringFixed(4), Available: t.Limit.Sub(a.Balance).StringFixed(4),
			StatementDay: optDay(t.StatementDay), DueDay: optDay(t.DueDay),
		}
		if t.Limit.IsPositive() {
			u := a.Balance.Div(t.Limit).Round(4).StringFixed(4)
			acc.Credit.Utilization = &u
		}
		if t.MonthlyRate.Valid {
			r := t.MonthlyRate.Decimal.StringFixed(4)
			acc.Credit.MonthlyRate = &r
		}
	}
	return acc
}

func toInstallments(in []credit.Installment) []Installment {
	out := make([]Installment, 0, len(in))
	for _, i := range in {
		out = append(out, Installment{
			Id: i.ID, AccountId: i.AccountID, Description: i.Description,
			Principal: i.Principal.StringFixed(4), Monthly: i.Monthly.StringFixed(4),
			TenorMonths: int(i.TenorMonths), PaidMonths: int(i.Paid), MonthsLeft: int(i.Left),
			Remaining: i.Remaining.StringFixed(4), StartMonth: openapi_types.Date{Time: i.StartMonth},
		})
	}
	return out
}

func (s *server) getAccount(w http.ResponseWriter, r *http.Request) {
	id, err := uuidParam(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, r, err)
		return
	}
	user := userFrom(r)
	accs, err := s.Ledger.Accounts(r.Context(), user, ledger.Asset, ledger.Liability)
	if err != nil {
		writeError(w, r, err)
		return
	}
	var acc *ledger.Account
	for i := range accs {
		if accs[i].ID == id {
			acc = &accs[i]
		}
	}
	if acc == nil {
		writeError(w, r, errNotFound)
		return
	}
	terms, err := s.Credit.Terms(r.Context(), user)
	if err != nil {
		writeError(w, r, err)
		return
	}
	insts, err := s.Credit.Installments(r.Context(), user, s.today())
	if err != nil {
		writeError(w, r, err)
		return
	}
	var t *credit.Terms
	if tt, ok := terms[id]; ok {
		t = &tt
	}
	mine := []credit.Installment{}
	for _, i := range insts {
		if i.AccountID == id && i.Active() {
			mine = append(mine, i)
		}
	}
	writeJSON(w, http.StatusOK, AccountDetail{Account: toAccount(*acc, t), Installments: toInstallments(mine)})
}

func (s *server) listEntries(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	f := ledger.EntryFilter{Cursor: q.Get("cursor")}
	if v := q.Get("account_id"); v != "" {
		id, err := uuidParam(v)
		if err != nil {
			writeError(w, r, err)
			return
		}
		f.AccountID = id
	}
	limit, err := intParam(r, "limit", 30, 1, 100)
	if err != nil {
		writeError(w, r, err)
		return
	}
	f.Limit = limit
	if f.From, err = dateParam(q.Get("from"), "from"); err != nil {
		writeError(w, r, err)
		return
	}
	if f.To, err = dateParam(q.Get("to"), "to"); err != nil {
		writeError(w, r, err)
		return
	}
	page, err := s.Ledger.Entries(r.Context(), userFrom(r), f)
	if err != nil {
		writeError(w, r, err)
		return
	}
	out := EntryPage{Entries: make([]Entry, 0, len(page.Entries))}
	if page.NextCursor != "" {
		out.NextCursor = &page.NextCursor
	}
	for _, e := range page.Entries {
		entry := Entry{
			Id: e.ID, Date: openapi_types.Date{Time: e.Date}, Description: e.Description,
			Kind: EntryKind(e.Kind), Postings: make([]EntryPosting, 0, len(e.Postings)),
		}
		if e.ReversesID.Valid {
			entry.ReversesId = &e.ReversesID.UUID
		}
		if e.ReversedBy.Valid {
			entry.ReversedBy = &e.ReversedBy.UUID
		}
		for _, p := range e.Postings {
			natural := p.Amount
			if p.AccountType == ledger.Liability || p.AccountType == ledger.Income || p.AccountType == ledger.Equity {
				natural = natural.Neg()
			}
			entry.Postings = append(entry.Postings, EntryPosting{
				AccountId: p.AccountID, AccountName: p.AccountName, AccountType: AccountType(p.AccountType),
				Subtype: p.Subtype, Currency: Currency(p.Currency),
				Amount: p.Amount.StringFixed(4), NaturalAmount: natural.StringFixed(4),
			})
		}
		out.Entries = append(out.Entries, entry)
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *server) getDebts(w http.ResponseWriter, r *http.Request) {
	d, err := s.Reports.Debts(r.Context(), userFrom(r), s.today())
	if err != nil {
		writeError(w, r, err)
		return
	}
	out := Debts{
		Currency: reports.Base, Total: d.Total.StringFixed(4),
		MonthlyInstallments: d.MonthlyInstallments.StringFixed(4), MonthlyIncome: d.MonthlyIncome.StringFixed(4),
		Headroom: d.Headroom.StringFixed(4), Accounts: make([]DebtAccount, 0, len(d.Accounts)),
	}
	if d.Ratio.Valid {
		ratio := d.Ratio.Decimal.StringFixed(4)
		zone := Zone(d.Zone)
		out.InstallmentRatio, out.Zone = &ratio, &zone
	}
	for _, a := range d.Accounts {
		out.Accounts = append(out.Accounts, DebtAccount{Account: toAccount(a.Account, a.Terms), Installments: toInstallments(a.Installments)})
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *server) financialHealth(w http.ResponseWriter, r *http.Request) {
	h, err := s.Reports.Health(r.Context(), userFrom(r), s.today())
	if err != nil {
		writeError(w, r, err)
		return
	}
	out := FinancialHealth{AsOf: openapi_types.Date{Time: h.AsOf}, Currency: reports.Base, Checks: make([]HealthCheck, 0, len(h.Checks))}
	for _, c := range h.Checks {
		hc := HealthCheck{
			Id: HealthCheckId(c.ID), Unit: HealthCheckUnit(c.Unit),
			Numerator: c.Numerator.StringFixed(4), Denominator: c.Denominator.StringFixed(4),
			OkThreshold: c.OK.String(), WarnThreshold: c.Warn.String(), HigherIsBetter: c.HigherIsBetter,
		}
		if c.Value.Valid {
			v, z := c.Value.Decimal.StringFixed(4), Zone(c.Zone)
			hc.Value, hc.Zone = &v, &z
		}
		out.Checks = append(out.Checks, hc)
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *server) cashflow(w http.ResponseWriter, r *http.Request) {
	today := s.today()
	month := time.Date(today.Year(), today.Month(), 1, 0, 0, 0, 0, time.UTC).AddDate(0, -1, 0)
	if v := r.URL.Query().Get("month"); v != "" {
		m, err := time.Parse("2006-01", v)
		if err != nil {
			writeError(w, r, fmt.Errorf("%w: month harus YYYY-MM", errBadParam))
			return
		}
		month = m
	}
	cf, err := s.Reports.Cashflow(r.Context(), userFrom(r), month)
	if err != nil {
		writeError(w, r, err)
		return
	}
	out := Cashflow{
		Month: cf.From.Format("2006-01"), Currency: reports.Base,
		Income: cf.Income.StringFixed(4), Expense: cf.Expense.StringFixed(4), Saved: cf.Saved.StringFixed(4),
		Nodes: make([]CashflowNode, 0, len(cf.Nodes)), Links: make([]CashflowLink, 0, len(cf.Links)),
	}
	if cf.Income.IsPositive() {
		rate := cf.Saved.Div(cf.Income).Round(4).StringFixed(4)
		out.SavedRate = &rate
	}
	for _, n := range cf.Nodes {
		node := CashflowNode{Id: n.ID, Kind: CashflowNodeKind(n.Kind)}
		if n.Label != "" {
			label := n.Label
			node.Label = &label
		}
		out.Nodes = append(out.Nodes, node)
	}
	for _, l := range cf.Links {
		out.Links = append(out.Links, CashflowLink{Source: l.Source, Target: l.Target, Value: l.Value.StringFixed(4)})
	}
	writeJSON(w, http.StatusOK, out)
}
