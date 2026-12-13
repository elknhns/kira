package engine

import "strconv"

// Month adalah bulan kalender, dihitung sebagai jumlah bulan sejak Januari tahun 0.
// Di JSON ditulis "YYYY-MM".
type Month int

func NewMonth(year, month int) Month { return Month(year*12 + month - 1) }

func (m Month) Year() int { return int(m) / 12 }
func (m Month) Num() int  { return int(m)%12 + 1 }

// String tanpa fmt: engine sengaja tidak memakai fmt supaya file WASM tetap kecil.
func (m Month) String() string {
	y, mo := strconv.Itoa(m.Year()), strconv.Itoa(m.Num())
	for len(y) < 4 {
		y = "0" + y
	}
	if len(mo) < 2 {
		mo = "0" + mo
	}
	return y + "-" + mo
}

func ParseMonth(s string) (Month, error) {
	if len(s) != 7 || s[4] != '-' {
		return 0, invalid("bulan " + strconv.Quote(s) + " harus berformat YYYY-MM")
	}
	y, err1 := strconv.Atoi(s[:4])
	mo, err2 := strconv.Atoi(s[5:])
	if err1 != nil || err2 != nil || mo < 1 || mo > 12 {
		return 0, invalid("bulan " + strconv.Quote(s) + " tidak valid")
	}
	return NewMonth(y, mo), nil
}
