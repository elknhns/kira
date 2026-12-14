package budget

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"kira/services/api/internal/ledger"
)

type ActionType string

const (
	// FundBudgets mengisi tiap amplop spending sebesar budgetnya di bulan (gajian + MonthOffset).
	FundBudgets ActionType = "fund_budgets"
	// AllocateFixed: nominal tetap ke satu amplop.
	AllocateFixed ActionType = "allocate_fixed"
	// AllocatePct: persen dari gaji.
	AllocatePct ActionType = "allocate_pct"
	// AllocateRestPct: persen dari sisa gaji saat aksi rest pertama dijalankan, jadi
	// 40% + 40% + 20% membagi habis sisa yang sama.
	AllocateRestPct ActionType = "allocate_rest_pct"
)

type Action struct {
	Type        ActionType
	Envelope    uuid.UUID       // semua kecuali FundBudgets
	Amount      decimal.Decimal // AllocateFixed
	Pct         decimal.Decimal // AllocatePct, AllocateRestPct (0 < pct ≤ 100)
	MonthOffset int             // FundBudgets: 1 = budget bulan depan (gaji akhir bulan untuk tagihan bulan depan)
}

// actionJSON adalah bentuk tersimpan di budget.rules.actions (schema_version 1).
type actionJSON struct {
	Type        ActionType       `json:"type"`
	Envelope    *uuid.UUID       `json:"envelope_id,omitempty"`
	Amount      *decimal.Decimal `json:"amount,omitempty"`
	Pct         *decimal.Decimal `json:"pct,omitempty"`
	MonthOffset *int             `json:"month_offset,omitempty"`
}

func (a Action) MarshalJSON() ([]byte, error) {
	j := actionJSON{Type: a.Type}
	switch a.Type {
	case FundBudgets:
		j.MonthOffset = &a.MonthOffset
	case AllocateFixed:
		j.Envelope, j.Amount = &a.Envelope, &a.Amount
	default:
		j.Envelope, j.Pct = &a.Envelope, &a.Pct
	}
	return json.Marshal(j)
}

func (a *Action) UnmarshalJSON(b []byte) error {
	var j actionJSON
	if err := json.Unmarshal(b, &j); err != nil {
		return err
	}
	*a = Action{Type: j.Type}
	if j.Envelope != nil {
		a.Envelope = *j.Envelope
	}
	if j.Amount != nil {
		a.Amount = *j.Amount
	}
	if j.Pct != nil {
		a.Pct = *j.Pct
	}
	if j.MonthOffset != nil {
		a.MonthOffset = *j.MonthOffset
	}
	return nil
}

var hundred = decimal.NewFromInt(100)

// validate memeriksa aksi terhadap amplop milik user (id → jenis).
func validate(actions []Action, envelopes map[uuid.UUID]ledger.EnvelopeKind) error {
	if len(actions) == 0 {
		return fmt.Errorf("%w: minimal satu aksi", ErrInvalidRule)
	}
	pct, rest := decimal.Zero, decimal.Zero
	for i, a := range actions {
		if a.Type != FundBudgets {
			k, ok := envelopes[a.Envelope]
			if !ok || (k != ledger.EnvelopeSpending && k != ledger.EnvelopeGoal) {
				return fmt.Errorf("%w: aksi %d: amplop tidak ditemukan", ErrInvalidRule, i+1)
			}
		}
		switch a.Type {
		case FundBudgets:
			if a.MonthOffset < 0 || a.MonthOffset > 1 {
				return fmt.Errorf("%w: aksi %d: month_offset harus 0 atau 1", ErrInvalidRule, i+1)
			}
		case AllocateFixed:
			if !a.Amount.IsPositive() {
				return fmt.Errorf("%w: aksi %d: nominal harus > 0", ErrInvalidRule, i+1)
			}
		case AllocatePct, AllocateRestPct:
			if !a.Pct.IsPositive() || a.Pct.GreaterThan(hundred) {
				return fmt.Errorf("%w: aksi %d: persen harus di antara 0 dan 100", ErrInvalidRule, i+1)
			}
			if a.Type == AllocatePct {
				pct = pct.Add(a.Pct)
			} else {
				rest = rest.Add(a.Pct)
			}
		default:
			return fmt.Errorf("%w: aksi %d: jenis %q tidak dikenal", ErrInvalidRule, i+1, a.Type)
		}
	}
	if pct.GreaterThan(hundred) || rest.GreaterThan(hundred) {
		return fmt.Errorf("%w: total persen melebihi 100", ErrInvalidRule)
	}
	return nil
}

// Line adalah satu baris hasil pembagian.
type Line struct {
	Envelope  uuid.UUID
	Source    ActionType
	Requested decimal.Decimal // yang diminta aksi (sudah dibulatkan ke bawah)
	Amount    decimal.Decimal // yang benar-benar dialokasikan (≤ Requested bila gaji tidak cukup)
}

// Plan adalah hasil membagi satu gaji. Leftover tetap di Belum dialokasikan.
type Plan struct {
	Income    decimal.Decimal
	Date      time.Time
	Lines     []Line
	Allocated decimal.Decimal
	Leftover  decimal.Decimal
}

// Short mengembalikan total yang diminta tetapi tidak terpenuhi karena gaji habis.
func (p Plan) Short() decimal.Decimal {
	s := decimal.Zero
	for _, l := range p.Lines {
		s = s.Add(l.Requested.Sub(l.Amount))
	}
	return s
}

// BudgetLine adalah budget satu amplop spending untuk bulan yang diisi FundBudgets, urut tampilan.
type BudgetLine struct {
	Envelope uuid.UUID
	Amount   decimal.Decimal
}

// MakePlan membagi income menurut aksi secara berurutan. Fungsi murni: Preview dan Run
// sama-sama memanggilnya. budgetsFor(offset) mengembalikan budget amplop spending untuk
// bulan gajian + offset. Setiap baris dibulatkan ke bawah ke rupiah utuh, dan tidak ada
// baris yang melebihi sisa gaji.
func MakePlan(income decimal.Decimal, date time.Time, actions []Action, budgetsFor func(offset int) []BudgetLine) Plan {
	p := Plan{Income: income, Date: date, Lines: []Line{}}
	remaining := decimal.Max(income, decimal.Zero)
	var restBase *decimal.Decimal
	add := func(env uuid.UUID, src ActionType, want decimal.Decimal) {
		want = decimal.Max(want.Floor(), decimal.Zero)
		got := decimal.Min(want, remaining)
		remaining = remaining.Sub(got)
		p.Lines = append(p.Lines, Line{Envelope: env, Source: src, Requested: want, Amount: got})
	}
	for _, a := range actions {
		switch a.Type {
		case FundBudgets:
			for _, bl := range budgetsFor(a.MonthOffset) {
				if bl.Amount.IsPositive() {
					add(bl.Envelope, FundBudgets, bl.Amount)
				}
			}
		case AllocateFixed:
			add(a.Envelope, AllocateFixed, a.Amount)
		case AllocatePct:
			add(a.Envelope, AllocatePct, income.Mul(a.Pct).Div(hundred))
		case AllocateRestPct:
			if restBase == nil {
				r := remaining
				restBase = &r
			}
			add(a.Envelope, AllocateRestPct, restBase.Mul(a.Pct).Div(hundred))
		}
	}
	p.Leftover = remaining
	p.Allocated = decimal.Max(income, decimal.Zero).Sub(remaining)
	return p
}
