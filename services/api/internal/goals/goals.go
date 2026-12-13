// Package goals: tujuan keuangan dan progresnya.
//
// Kartu modul
//
//   - Tujuan = amplop berjenis `goal` (dimiliki ledger) + target nominal, tanggal, prioritas
//     (schema goals). Uang tujuan tetap ada di rekening; amplop hanya menandai untuk apa.
//   - Set: pasang/ubah target sebuah amplop goal milik user. List: tujuan + saldo amplop,
//     urut prioritas (urutan ini juga dipakai simulasi: tujuan ke-n dianggap siap bila
//     tujuan 1..n−1 tetap utuh).
//   - Kapan tujuan tercapai dihitung engine simulasi (packages/engine), bukan di sini.
//   - Error: ErrGoalInvalid; ledger.ErrNotFound bila amplop bukan milik user / bukan goal.
//
// Test: task test:api -- ./internal/goals/...
package goals

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shopspring/decimal"

	"kira/services/api/internal/goals/store"
	"kira/services/api/internal/ledger"
)

var ErrGoalInvalid = errors.New("tujuan tidak valid")

type Goal struct {
	EnvelopeID uuid.UUID
	Name       string
	Target     decimal.Decimal
	TargetDate *time.Time
	Priority   int16
	Saved      decimal.Decimal // saldo amplop saat ini
	Progress   decimal.Decimal // Saved ÷ Target, 4 desimal, dibatasi 0..1
}

type Goals struct {
	q      *store.Queries
	ledger *ledger.Ledger
}

func New(db *pgxpool.Pool, l *ledger.Ledger) *Goals { return &Goals{q: store.New(db), ledger: l} }

// goalEnvelopes: amplop goal milik user, per ID.
func (g *Goals) goalEnvelopes(ctx context.Context, user uuid.UUID) (map[uuid.UUID]ledger.Envelope, error) {
	envs, err := g.ledger.Envelopes(ctx, user)
	if err != nil {
		return nil, err
	}
	out := map[uuid.UUID]ledger.Envelope{}
	for _, e := range envs {
		if e.Kind == ledger.EnvelopeGoal {
			out[e.ID] = e
		}
	}
	return out, nil
}

func (g *Goals) Set(ctx context.Context, user, envelope uuid.UUID, target decimal.Decimal, date *time.Time, priority int16) error {
	if !target.IsPositive() || priority < 0 {
		return ErrGoalInvalid
	}
	envs, err := g.goalEnvelopes(ctx, user)
	if err != nil {
		return err
	}
	if _, ok := envs[envelope]; !ok {
		return ledger.ErrNotFound
	}
	return g.q.UpsertGoal(ctx, store.UpsertGoalParams{EnvelopeID: envelope, TargetAmount: target, TargetDate: date, Priority: priority})
}

func (g *Goals) List(ctx context.Context, user uuid.UUID) ([]Goal, error) {
	rows, err := g.q.GoalsForUser(ctx, user)
	if err != nil {
		return nil, err
	}
	envs, err := g.goalEnvelopes(ctx, user)
	if err != nil {
		return nil, err
	}
	out := make([]Goal, 0, len(rows))
	for _, r := range rows {
		progress := r.Balance.Div(r.TargetAmount).Round(4)
		progress = decimal.Max(decimal.Zero, decimal.Min(progress, decimal.NewFromInt(1)))
		out = append(out, Goal{EnvelopeID: r.EnvelopeID, Name: envs[r.EnvelopeID].Name, Target: r.TargetAmount, TargetDate: r.TargetDate, Priority: r.Priority, Saved: r.Balance, Progress: progress})
	}
	return out, nil
}
