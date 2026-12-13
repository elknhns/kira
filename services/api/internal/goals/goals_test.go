package goals_test

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"kira/services/api/internal/goals"
	"kira/services/api/internal/ledger"
	"kira/services/api/internal/platform"
)

func TestSetAndListGoalsInPriorityOrder(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL tidak diisi")
	}
	ctx := context.Background()
	db, err := platform.Connect(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(db.Close)
	l := ledger.New(db)
	g := goals.New(db, l)
	user := uuid.New()

	dp, err := l.CreateEnvelope(ctx, user, "DP rumah", ledger.EnvelopeGoal, 1)
	if err != nil {
		t.Fatal(err)
	}
	emergency, _ := l.CreateEnvelope(ctx, user, "Dana darurat", ledger.EnvelopeGoal, 2)
	food, _ := l.CreateEnvelope(ctx, user, "Makan", ledger.EnvelopeSpending, 3)
	date := time.Date(2030, 12, 31, 0, 0, 0, 0, time.UTC)

	if err := g.Set(ctx, user, dp, decimal.RequireFromString("250000000"), &date, 2); err != nil {
		t.Fatal(err)
	}
	if err := g.Set(ctx, user, emergency, decimal.RequireFromString("60000000"), nil, 1); err != nil {
		t.Fatal(err)
	}
	// Ubah target: upsert, bukan baris baru.
	if err := g.Set(ctx, user, dp, decimal.RequireFromString("300000000"), &date, 2); err != nil {
		t.Fatal(err)
	}

	list, err := g.List(ctx, user)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 2 || list[0].Name != "Dana darurat" || list[1].Name != "DP rumah" {
		t.Fatalf("list = %+v", list)
	}
	if !list[1].Target.Equal(decimal.RequireFromString("300000000")) || list[1].TargetDate == nil || !list[0].Saved.IsZero() {
		t.Fatalf("dp = %+v", list[1])
	}

	if err := g.Set(ctx, user, food, decimal.RequireFromString("1"), nil, 3); !errors.Is(err, ledger.ErrNotFound) {
		t.Errorf("amplop non-goal: err = %v", err)
	}
	if err := g.Set(ctx, uuid.New(), dp, decimal.RequireFromString("1"), nil, 1); !errors.Is(err, ledger.ErrNotFound) {
		t.Errorf("amplop user lain: err = %v", err)
	}
	if err := g.Set(ctx, user, dp, decimal.Zero, nil, 1); !errors.Is(err, goals.ErrGoalInvalid) {
		t.Errorf("target nol: err = %v", err)
	}
	if other, _ := g.List(ctx, uuid.New()); len(other) != 0 {
		t.Errorf("user lain melihat %d tujuan", len(other))
	}
}
