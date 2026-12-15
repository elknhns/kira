package httpapi

import (
	"fmt"
	"net/http"

	"github.com/shopspring/decimal"

	"kira/services/api/internal/ledger"
	"kira/services/api/internal/profile"
)

func (s *server) getMe(w http.ResponseWriter, r *http.Request) {
	st, err := s.Profile.Settings(r.Context(), userFrom(r))
	if err != nil {
		writeError(w, r, err)
		return
	}
	out := Me{Onboarded: st.Onboarded, Locale: MeLocale(st.Locale)}
	if userFrom(r) == s.DemoUserID {
		out.Onboarded = true // demo memakai data persona Raka, tidak lewat wizard
	}
	if st.PaydayDay != nil {
		d := int(*st.PaydayDay)
		out.PaydayDay = &d
	}
	if st.ExpectedIncome != nil {
		v := st.ExpectedIncome.StringFixed(4)
		out.ExpectedIncome = &v
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *server) completeOnboarding(w http.ResponseWriter, r *http.Request) {
	user, ok := s.writable(w, r)
	if !ok {
		return
	}
	var req OnboardingRequest
	if err := decodeBody(r, &req); err != nil {
		writeError(w, r, err)
		return
	}
	in, err := toOnboarding(req)
	if err != nil {
		writeError(w, r, err)
		return
	}
	if err := s.Profile.Onboard(r.Context(), user, in); err != nil {
		writeError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// toOnboarding hanya menerjemahkan bentuk; aturan bisnis divalidasi profile.Onboard.
func toOnboarding(req OnboardingRequest) (profile.Onboarding, error) {
	balance, err := parseMoney("account.balance", req.Account.Balance)
	if err != nil {
		return profile.Onboarding{}, err
	}
	income, err := parseMoney("income", req.Income)
	if err != nil {
		return profile.Onboarding{}, err
	}
	out := profile.Onboarding{
		Locale: string(req.Locale), PaydayDay: int16(req.PaydayDay), Income: income,
		Account: profile.FirstAccount{
			Name: req.Account.Name, Subtype: string(req.Account.Subtype), Balance: balance, OnBudget: req.Account.OnBudget,
		},
		Envelopes: make([]profile.EnvelopePlan, 0, len(req.Envelopes)),
	}
	if req.PaydayDay < 1 || req.PaydayDay > 31 {
		out.PaydayDay = 0 // ditolak validate
	}
	for _, e := range req.Envelopes {
		p := profile.EnvelopePlan{Name: e.Name, Kind: ledger.EnvelopeKind(e.Kind)}
		if e.MonthlyBudget != nil {
			v, err := parseMoney("monthly_budget", *e.MonthlyBudget)
			if err != nil {
				return profile.Onboarding{}, err
			}
			p.Monthly = &v
		}
		if e.Pct != nil {
			v, err := decimal.NewFromString(*e.Pct)
			if err != nil {
				return profile.Onboarding{}, fmt.Errorf("%w: pct bukan angka desimal", errBadParam)
			}
			p.Pct = &v
		}
		out.Envelopes = append(out.Envelopes, p)
	}
	return out, nil
}
