package credit

import (
	"testing"
	"time"

	"github.com/shopspring/decimal"
)

func TestProgressCountsCurrentMonthAsPaid(t *testing.T) {
	month := func(y int, m time.Month) time.Time { return time.Date(y, m, 1, 0, 0, 0, 0, time.UTC) }
	laptop := Installment{Monthly: decimal.NewFromInt(500000), TenorMonths: 12, StartMonth: month(2026, time.September)}
	cases := []struct {
		asOf       time.Time
		paid, left int16
		remaining  string
		active     bool
	}{
		{month(2026, time.August), 0, 12, "6000000", false}, // belum mulai
		{time.Date(2026, 12, 13, 0, 0, 0, 0, time.UTC), 4, 8, "4000000", true},
		{month(2027, time.August), 12, 0, "0", false},
		{month(2028, time.January), 12, 0, "0", false}, // tidak lewat dari tenor
	}
	for _, c := range cases {
		got := progress(laptop, c.asOf)
		if got.Paid != c.paid || got.Left != c.left || got.Remaining.String() != c.remaining || got.Active() != c.active {
			t.Errorf("asOf %s: paid %d left %d sisa %s aktif %v; mau %d %d %s %v",
				c.asOf.Format("2006-01"), got.Paid, got.Left, got.Remaining, got.Active(), c.paid, c.left, c.remaining, c.active)
		}
	}
}
