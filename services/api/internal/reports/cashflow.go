package reports

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"kira/services/api/internal/ledger"
)

// NodeKind menentukan peran node di diagram Sankey. Label untuk hub/saved/deficit
// diterjemahkan di UI; node income/expense memakai nama akun.
type NodeKind string

const (
	NodeIncome  NodeKind = "income"
	NodeHub     NodeKind = "hub" // total pemasukan bulan ini
	NodeExpense NodeKind = "expense"
	NodeSaved   NodeKind = "saved"   // sisa yang tidak dibelanjakan
	NodeDeficit NodeKind = "deficit" // belanja melebihi pemasukan, ditutup dari tabungan
)

type CashflowNode struct {
	ID    string
	Kind  NodeKind
	Label string
}

type CashflowLink struct {
	Source, Target string
	Value          decimal.Decimal
}

type Cashflow struct {
	From, To               time.Time
	Income, Expense, Saved decimal.Decimal // Saved boleh negatif
	Nodes                  []CashflowNode
	Links                  []CashflowLink
}

// Cashflow menyusun arus pemasukan → pengeluaran untuk satu bulan kalender, dalam IDR.
// Kurs akun non-IDR memakai kurs pada akhir rentang.
func (r *Reports) Cashflow(ctx context.Context, user uuid.UUID, month time.Time) (Cashflow, error) {
	from := time.Date(month.Year(), month.Month(), 1, 0, 0, 0, 0, time.UTC)
	cf := Cashflow{From: from, To: from.AddDate(0, 1, -1)}
	flows, err := r.ledger.Flows(ctx, user, cf.From, cf.To)
	if err != nil {
		return Cashflow{}, err
	}
	const hub = "hub"
	var incomes, expenses []CashflowLink
	for _, f := range flows {
		rate, _, err := r.market.Rate(ctx, f.Currency, Base, cf.To)
		if err != nil {
			return Cashflow{}, err
		}
		v := f.Amount.Mul(rate).Round(0)
		if !v.IsPositive() {
			continue // mis. pengeluaran yang seluruhnya dikoreksi
		}
		id := f.AccountID.String()
		if f.Type == ledger.Income {
			cf.Income = cf.Income.Add(v)
			cf.Nodes = append(cf.Nodes, CashflowNode{ID: id, Kind: NodeIncome, Label: f.Name})
			incomes = append(incomes, CashflowLink{Source: id, Target: hub, Value: v})
		} else {
			cf.Expense = cf.Expense.Add(v)
			cf.Nodes = append(cf.Nodes, CashflowNode{ID: id, Kind: NodeExpense, Label: f.Name})
			expenses = append(expenses, CashflowLink{Source: hub, Target: id, Value: v})
		}
	}
	cf.Saved = cf.Income.Sub(cf.Expense)
	if len(flows) == 0 {
		return cf, nil
	}
	cf.Nodes = append(cf.Nodes, CashflowNode{ID: hub, Kind: NodeHub})
	cf.Links = append(incomes, expenses...)
	switch {
	case cf.Saved.IsPositive():
		cf.Nodes = append(cf.Nodes, CashflowNode{ID: "saved", Kind: NodeSaved})
		cf.Links = append(cf.Links, CashflowLink{Source: hub, Target: "saved", Value: cf.Saved})
	case cf.Saved.IsNegative():
		cf.Nodes = append(cf.Nodes, CashflowNode{ID: "deficit", Kind: NodeDeficit})
		cf.Links = append(cf.Links, CashflowLink{Source: "deficit", Target: hub, Value: cf.Saved.Neg()})
	}
	return cf, nil
}
