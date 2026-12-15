package importer

import (
	"testing"
	"time"

	"github.com/shopspring/decimal"
)

func ip(i int) *int { return &i }

var today = time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC)

// Bentuk ekspor mutasi KlikBCA: baris info di atas, tanggal '15/11 tanpa tahun, nominal dengan
// kolom DB/CR terpisah, baris PEND dan saldo di bawah.
const bcaLike = `No. rekening : ,'0000000000
Nama : ,UJI
Periode : ,01/11/2026 - 15/12/2026
,
Tanggal Transaksi,Keterangan,Cabang,Jumlah,,Saldo
'01/11,'TRSF E-BANKING DB 0111/FTSCY/WS95031 25000.00 KOPI KENANGAN,'0000,"25,000.00",DB,"1,000,000.00"
'01/11,'TRSF E-BANKING DB 0111/FTSCY/WS95032 25000.00 KOPI KENANGAN,'0000,"25,000.00",DB,"975,000.00"
'25/11,'KR OTOMATIS GAJI PT CONTOH,'0000,"10,000,000.00",CR,"10,975,000.00"
'14/12,'BIAYA ADM,'0000,"10,000.00",DB,"10,965,000.00"
'PEND,'TRSF E-BANKING DB GOPAY,'0000,"50,000.00",DB,
Saldo Awal,"1,025,000.00"
`

func TestParseBCALike(t *testing.T) {
	m := Mapping{SkipRows: 5, DateCol: ip(0), DateFormat: DM, DescCols: []int{1}, AmountCol: ip(3), SignCol: ip(4)}
	p, err := Parse(bcaLike, m, today)
	if err != nil {
		t.Fatal(err)
	}
	if p.Delimiter != "comma" || p.Lines != 11 || len(p.Sample) != 11 {
		t.Fatalf("delimiter %q lines %d sample %d", p.Delimiter, p.Lines, len(p.Sample))
	}
	if p.Sample[5][0] != "01/11" {
		t.Errorf("sample tanpa apostrof: %q", p.Sample[5][0])
	}
	if len(p.Rows) != 4 || p.Skipped != 2 { // PEND dan Saldo Awal
		t.Fatalf("rows %d skipped %d: %+v", len(p.Rows), p.Skipped, p.Rows)
	}
	want := []struct {
		date   string
		amount string
	}{{"2026-11-01", "-25000"}, {"2026-11-01", "-25000"}, {"2026-11-25", "10000000"}, {"2026-12-14", "-10000"}}
	for i, w := range want {
		r := p.Rows[i]
		if r.Date.Format(time.DateOnly) != w.date || !r.Amount.Equal(decimal.RequireFromString(w.amount)) || r.Err != "" {
			t.Errorf("row %d: %s %s %q", i, r.Date.Format(time.DateOnly), r.Amount, r.Err)
		}
	}
	if p.Rows[0].Key == p.Rows[1].Key {
		t.Error("dua kopi di hari yang sama harus punya key berbeda")
	}
	again, _ := Parse(bcaLike, m, today)
	if again.Rows[1].Key != p.Rows[1].Key {
		t.Error("file yang sama harus menghasilkan key yang sama")
	}
}

func TestParseDebitCreditSemicolon(t *testing.T) {
	csv := "Tanggal;Keterangan;Debet;Kredit\n" +
		"03-11-2026;Belanja Indomaret;125.500,00;\n" +
		"04-11-2026;Transfer masuk;;2.000.000,00\n" +
		"05-11-2026;Rusak;abc;\n" +
		"20-12-2026;Masa depan;1.000,00;\n"
	m := Mapping{SkipRows: 1, DateCol: ip(0), DescCols: []int{1}, DebitCol: ip(2), CreditCol: ip(3), DecimalSep: ","}
	p, err := Parse(csv, m, today)
	if err != nil {
		t.Fatal(err)
	}
	if p.Delimiter != "semicolon" || len(p.Rows) != 4 {
		t.Fatalf("%q %d", p.Delimiter, len(p.Rows))
	}
	if !p.Rows[0].Amount.Equal(decimal.RequireFromString("-125500")) || !p.Rows[1].Amount.Equal(decimal.RequireFromString("2000000")) {
		t.Errorf("amounts %s %s", p.Rows[0].Amount, p.Rows[1].Amount)
	}
	if p.Rows[2].Err != "amount" || p.Rows[3].Err != "future" {
		t.Errorf("errs %q %q", p.Rows[2].Err, p.Rows[3].Err)
	}
}

func TestParseIncompleteMappingOnlySamples(t *testing.T) {
	p, err := Parse("a\tb\n1\t2\n", Mapping{}, today)
	if err != nil {
		t.Fatal(err)
	}
	if p.Delimiter != "tab" || len(p.Sample) != 2 || p.Rows != nil {
		t.Fatalf("%+v", p)
	}
}

func TestParseAmount(t *testing.T) {
	cases := []struct{ in, sep, want string }{
		{"1,234,567.89", "", "1234567.89"},
		{"1.234.567,89", "", "1234567.89"},
		{"Rp 50.000", "", "50000"},
		{"50,000", "", "50000"},
		{"(25,000.00)", "", "-25000"},
		{"50,000.00 DB", "", "-50000"},
		{"50,000.00 CR", "", "50000"},
		{"18000-", "", "-18000"},
		{"-18.000", ",", "-18000"},
		{"12.5", ".", "12.5"},
		{"IDR 1.000", "", "1000"},
	}
	for _, c := range cases {
		got, err := parseAmount(c.in, c.sep)
		if err != nil || !got.Equal(decimal.RequireFromString(c.want)) {
			t.Errorf("parseAmount(%q) = %s, %v; want %s", c.in, got, err, c.want)
		}
	}
	for _, bad := range []string{"", "abc", "1.2.3,4,5"} {
		if _, err := parseAmount(bad, "."); err == nil {
			t.Errorf("parseAmount(%q) harus gagal", bad)
		}
	}
}

func TestParseDate(t *testing.T) {
	cases := []struct {
		in   string
		f    DateFormat
		want string
	}{
		{"01/11/2026", DMY, "2026-11-01"},
		{"2026-11-01 10:22:00", YMD, "2026-11-01"},
		{"11/01/2026", MDY, "2026-11-01"},
		{"01 Agu 2026", DMY, "2026-08-01"},
		{"01-Okt-26", DMY, "2026-10-01"},
		{"20/12", DM, "2025-12-20"}, // sesudah hari ini → tahun lalu
		{"01/12", DM, "2026-12-01"},
	}
	for _, c := range cases {
		got, ok := parseDate(c.in, c.f, today)
		if !ok || got.Format(time.DateOnly) != c.want {
			t.Errorf("parseDate(%q, %s) = %s %v; want %s", c.in, c.f, got.Format(time.DateOnly), ok, c.want)
		}
	}
	for _, bad := range []string{"PEND", "31/02/2026", "Saldo Awal", ""} {
		if _, ok := parseDate(bad, DMY, today); ok {
			t.Errorf("parseDate(%q) harus gagal", bad)
		}
	}
}

func TestNormalize(t *testing.T) {
	a := normalize("TRSF E-BANKING DB 0111/FTSCY/WS95031 25000.00 KOPI KENANGAN")
	b := normalize("TRSF E-BANKING DB 0212/FTSCY/WS11111 18000.00 KOPI KENANGAN")
	if a != b || a != "trsf e banking db ftscy ws kopi kenangan" {
		t.Errorf("%q vs %q", a, b)
	}
}
