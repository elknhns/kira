package reports

import (
	"testing"

	"github.com/shopspring/decimal"
)

func TestCheckZones(t *testing.T) {
	d := decimal.RequireFromString
	for _, c := range []struct {
		name           string
		num, den       string
		ok, warn       string
		higherIsBetter bool
		want           Zone
	}{
		{"dana darurat cukup", "60", "10", "6", "3", true, ZoneOK},
		{"dana darurat tepat di ambang waspada", "30", "10", "6", "3", true, ZoneWarn},
		{"dana darurat kurang", "29", "10", "6", "3", true, ZoneDanger},
		{"rasio cicilan aman", "29", "100", "0.30", "0.35", false, ZoneOK},
		{"rasio cicilan tepat 30%", "30", "100", "0.30", "0.35", false, ZoneWarn},
		{"rasio cicilan tepat 35%", "35", "100", "0.30", "0.35", false, ZoneDanger},
		{"tabungan negatif", "-5", "100", "0.20", "0.10", true, ZoneDanger},
	} {
		got := check(CheckEmergencyFund, UnitRatio, d(c.num), d(c.den), d(c.ok), d(c.warn), c.higherIsBetter)
		if got.Zone != c.want || !got.Value.Valid {
			t.Errorf("%s: zone %q valid %v, mau %q", c.name, got.Zone, got.Value.Valid, c.want)
		}
	}
	if got := check(CheckSavingsRate, UnitRatio, d("5"), decimal.Zero, d("0.2"), d("0.1"), true); got.Value.Valid || got.Zone != "" {
		t.Errorf("penyebut nol harus tanpa nilai dan zona: %+v", got)
	}
}
