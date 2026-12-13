package httpapi

import (
	"net/http"

	openapi_types "github.com/oapi-codegen/runtime/types"

	"kira/services/api/internal/goals"
)

func toGoals(gs []goals.Goal) []Goal {
	out := make([]Goal, 0, len(gs))
	for _, g := range gs {
		goal := Goal{Id: g.EnvelopeID, Name: g.Name, Target: g.Target.StringFixed(4), Saved: g.Saved.StringFixed(4), Progress: g.Progress.StringFixed(4), Priority: int(g.Priority)}
		if g.TargetDate != nil {
			goal.TargetDate = &openapi_types.Date{Time: *g.TargetDate}
		}
		out = append(out, goal)
	}
	return out
}

func (s *server) listGoals(w http.ResponseWriter, r *http.Request) {
	gs, err := s.Goals.List(r.Context(), userFrom(r))
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, GoalList{Goals: toGoals(gs)})
}

func (s *server) simulationBaseline(w http.ResponseWriter, r *http.Request) {
	b, err := s.Sim.Baseline(r.Context(), userFrom(r), s.today())
	if err != nil {
		writeError(w, r, err)
		return
	}
	in := b.Input
	out := SimulationBaseline{
		AsOf: openapi_types.Date{Time: b.AsOf}, AverageFrom: openapi_types.Date{Time: b.AverageFrom}, AverageTo: openapi_types.Date{Time: b.AverageTo},
		MonthlyIncome: b.MonthlyIncome.StringFixed(4), MonthlyExpense: b.MonthlyExpense.StringFixed(4), MonthlyInstallments: b.MonthlyInstallments.StringFixed(4),
		Goals: toGoals(b.Goals),
		Input: EngineInput{
			StartMonth: in.StartMonth, HorizonMonths: in.HorizonMonths, Liquid: in.Liquid, MonthlySaving: in.MonthlySaving,
			MonthlyIncome: in.MonthlyIncome, AnnualReturn: in.AnnualReturn, Inflation: in.Inflation,
			Installments: make([]EngineInstallment, 0, len(in.Installments)), Goals: make([]EngineGoal, 0, len(in.Goals)), Events: []map[string]any{},
		},
	}
	for _, i := range in.Installments {
		out.Input.Installments = append(out.Input.Installments, EngineInstallment{Name: i.Name, Monthly: i.Monthly, MonthsLeft: i.MonthsLeft})
	}
	for _, g := range in.Goals {
		out.Input.Goals = append(out.Input.Goals, EngineGoal{Id: g.ID, Name: g.Name, Target: g.Target, TargetMonth: g.TargetMonth, InflationLinked: g.InflationLinked})
	}
	writeJSON(w, http.StatusOK, out)
}
