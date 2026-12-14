//go:build js && wasm

package main

import (
	"errors"
	"syscall/js"

	"kira/packages/engine"
)

// decodeInput memetakan objek JS (bentuk sama dengan JSON engine.Input) ke engine.Input.
func decodeInput(v js.Value) (engine.Input, error) {
	if v.Type() != js.TypeObject {
		return engine.Input{}, errors.New("input harus objek")
	}
	start, err := month(v, "start_month")
	if err != nil {
		return engine.Input{}, err
	}
	if start == nil {
		return engine.Input{}, errors.New("start_month wajib diisi (YYYY-MM)")
	}
	in := engine.Input{
		StartMonth:    *start,
		HorizonMonths: integer(v, "horizon_months"),
		Liquid:        num(v, "liquid"),
		MonthlySaving: num(v, "monthly_saving"),
		MonthlyIncome: num(v, "monthly_income"),
		AnnualReturn:  num(v, "annual_return"),
		Inflation:     num(v, "inflation"),
	}
	each(v, "installments", func(x js.Value) error {
		in.Installments = append(in.Installments, engine.Installment{Name: str(x, "name"), Monthly: num(x, "monthly"), MonthsLeft: integer(x, "months_left")})
		return nil
	})
	if err := each(v, "goals", func(x js.Value) error {
		target, err := month(x, "target_month")
		in.Goals = append(in.Goals, engine.Goal{ID: str(x, "id"), Name: str(x, "name"), Target: num(x, "target"), TargetMonth: target, InflationLinked: boolean(x, "inflation_linked")})
		return err
	}); err != nil {
		return in, err
	}
	err = each(v, "events", func(x js.Value) error {
		m, err := month(x, "month")
		in.Events = append(in.Events, engine.Event{
			Type: engine.EventType(str(x, "type")), Month: m,
			Price: num(x, "price"), DownPayment: num(x, "down_payment"), Costs: num(x, "costs"),
			AnnualRate: num(x, "annual_rate"), Years: integer(x, "years"), ReserveGoal: str(x, "reserve_goal"),
			Drop: num(x, "drop"), Amount: num(x, "amount"), Months: integer(x, "months"),
		})
		return err
	})
	return in, err
}

func field(v js.Value, k string) (js.Value, bool) {
	f := v.Get(k)
	return f, f.Type() != js.TypeUndefined && f.Type() != js.TypeNull
}

func num(v js.Value, k string) float64 {
	if f, ok := field(v, k); ok && f.Type() == js.TypeNumber {
		return f.Float()
	}
	return 0
}

func integer(v js.Value, k string) int { return int(num(v, k)) }

func str(v js.Value, k string) string {
	if f, ok := field(v, k); ok && f.Type() == js.TypeString {
		return f.String()
	}
	return ""
}

func boolean(v js.Value, k string) bool {
	f, ok := field(v, k)
	return ok && f.Type() == js.TypeBoolean && f.Bool()
}

func month(v js.Value, k string) (*engine.Month, error) {
	s := str(v, k)
	if s == "" {
		return nil, nil
	}
	m, err := engine.ParseMonth(s)
	if err != nil {
		return nil, err
	}
	return &m, nil
}

func each(v js.Value, k string, fn func(js.Value) error) error {
	f, ok := field(v, k)
	if !ok {
		return nil
	}
	for i := range f.Length() {
		if err := fn(f.Index(i)); err != nil {
			return err
		}
	}
	return nil
}
