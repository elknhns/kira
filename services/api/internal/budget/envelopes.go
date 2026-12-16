package budget

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"

	"kira/services/api/internal/ledger"
)

// ErrEnvelopeInUse: amplop masih dipakai aksi sebuah aturan gajian, jadi tidak boleh diarsipkan.
var ErrEnvelopeInUse = errors.New("budget: amplop dipakai aturan gajian")

// CreateEnvelope membuat amplop spending/goal di urutan paling bawah.
func (b *Budget) CreateEnvelope(ctx context.Context, user uuid.UUID, name string, kind ledger.EnvelopeKind) (uuid.UUID, error) {
	envs, err := b.ledger.Envelopes(ctx, user)
	if err != nil {
		return uuid.Nil, err
	}
	order := int32(0)
	for _, e := range envs {
		order = max(order, e.SortOrder)
	}
	return b.ledger.CreateEnvelope(ctx, user, name, kind, order+1)
}

// ArchiveEnvelope mengarsipkan amplop bersaldo nol yang tidak dipakai aturan mana pun.
// Aturan dicek di sini (bukan di ledger) karena aturan milik modul budget.
func (b *Budget) ArchiveEnvelope(ctx context.Context, user, envelope uuid.UUID) error {
	rules, err := b.Rules(ctx, user)
	if err != nil {
		return err
	}
	for _, r := range rules {
		for _, a := range r.Actions {
			if a.Type != FundBudgets && a.Envelope == envelope {
				return fmt.Errorf("%w: %s", ErrEnvelopeInUse, r.Name)
			}
		}
	}
	return b.ledger.ArchiveEnvelope(ctx, user, envelope)
}
