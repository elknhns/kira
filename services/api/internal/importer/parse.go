package importer

import (
	"bytes"
	"crypto/sha256"
	"encoding/csv"
	"encoding/hex"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/shopspring/decimal"
)

const (
	MaxContent   = 1 << 20 // 1 MB teks CSV
	MaxRows      = 2000
	sampleLines  = 15
	maxCellShown = 80
	maxDescRunes = 140 // sama dengan batas catatan transaksi di ledger
)

// DateFormat: urutan hari/bulan/tahun. Pemisahnya bebas (/ - . spasi), bulan boleh nama
// (Jan, Agu, Okt, Des …), tahun 2 digit = 20xx. "dm" tanpa tahun (mis. mutasi KlikBCA):
// tahun diambil dari hari ini, mundur setahun bila jatuh di masa depan.
type DateFormat string

const (
	DMY DateFormat = "dmy"
	YMD DateFormat = "ymd"
	MDY DateFormat = "mdy"
	DM  DateFormat = "dm"
)

// delimiters: nama pemisah kolom (nama, bukan karakter, supaya aman di JSON & enum OpenAPI).
var delimiters = map[string]rune{"comma": ',', "semicolon": ';', "tab": '\t'}

// Mapping: cara membaca satu file CSV. Kolom dihitung dari 0. Nominal diambil dari AmountCol
// (bertanda, boleh berakhiran CR/DB, opsional ditentukan SignCol) atau dari DebitCol + CreditCol.
// Hasilnya bertanda dari sisi akun: negatif = uang keluar, positif = uang masuk. Invert membalik
// tanda (untuk file yang menulis belanja sebagai angka positif, mis. tagihan kartu kredit).
type Mapping struct {
	Delimiter  string     `json:"delimiter"`
	SkipRows   int        `json:"skip_rows"`
	DateCol    *int       `json:"date_col"`
	DateFormat DateFormat `json:"date_format"`
	DescCols   []int      `json:"desc_cols"`
	AmountCol  *int       `json:"amount_col"`
	SignCol    *int       `json:"sign_col"`
	DebitCol   *int       `json:"debit_col"`
	CreditCol  *int       `json:"credit_col"`
	DecimalSep string     `json:"decimal_sep"`
	Invert     bool       `json:"invert"`
}

// Complete: cukup untuk membaca baris (kolom tanggal, keterangan, dan nominal sudah dipilih).
func (m Mapping) Complete() bool {
	amount := m.AmountCol != nil || (m.DebitCol != nil && m.CreditCol != nil)
	return m.DateCol != nil && len(m.DescCols) > 0 && amount
}

func (m Mapping) validate() error {
	switch {
	case m.Delimiter != "" && delimiters[m.Delimiter] == 0:
		return invalidf("pemisah kolom harus koma, titik koma, atau tab")
	case m.SkipRows < 0 || m.SkipRows > 50:
		return invalidf("baris yang dilewati 0–50")
	case m.DecimalSep != "" && m.DecimalSep != "." && m.DecimalSep != ",":
		return invalidf("pemisah desimal harus titik atau koma")
	case len(m.DescCols) > 5:
		return invalidf("maksimal 5 kolom keterangan")
	}
	switch m.DateFormat {
	case "", DMY, YMD, MDY, DM:
	default:
		return invalidf("format tanggal tidak dikenal")
	}
	for _, c := range append([]*int{m.DateCol, m.AmountCol, m.SignCol, m.DebitCol, m.CreditCol}, ptrs(m.DescCols)...) {
		if c != nil && (*c < 0 || *c > 99) {
			return invalidf("nomor kolom 0–99")
		}
	}
	return nil
}

func ptrs(xs []int) []*int {
	out := make([]*int, len(xs))
	for i := range xs {
		out[i] = &xs[i]
	}
	return out
}

// Row: satu baris mutasi yang terbaca. Key stabil untuk isi yang sama (lihat rowKey).
type Row struct {
	Line        int // nomor baris di file, mulai 1
	Key         string
	Date        time.Time
	Description string
	Amount      decimal.Decimal // negatif = keluar, positif = masuk
	Err         string          // "amount" | "zero" | "future"; kosong = valid
}

// Parsed: hasil membaca file. Sample = baris mentah teratas (untuk memilih kolom),
// Skipped = baris data yang tanggalnya tidak terbaca (judul, saldo awal/akhir, PEND).
type Parsed struct {
	Delimiter string
	Sample    [][]string
	Lines     int
	Rows      []Row
	Skipped   int
}

// Parse membaca content dengan mapping. Bila mapping belum lengkap, hanya Sample yang terisi.
func Parse(content string, m Mapping, today time.Time) (Parsed, error) {
	if len(content) > MaxContent {
		return Parsed{}, invalidf("file maksimal 1 MB")
	}
	if !utf8.ValidString(content) {
		return Parsed{}, invalidf("file harus teks UTF-8")
	}
	if err := m.validate(); err != nil {
		return Parsed{}, err
	}
	content = strings.TrimPrefix(content, "\uFEFF")
	out := Parsed{Delimiter: m.Delimiter}
	if out.Delimiter == "" {
		out.Delimiter = sniffDelimiter(content)
	}
	records, err := readAll(content, out.Delimiter)
	if err != nil {
		return Parsed{}, err
	}
	out.Lines = len(records)
	for i := 0; i < len(records) && i < sampleLines; i++ {
		row := make([]string, len(records[i]))
		for j, c := range records[i] {
			row[j] = truncate(clean(c), maxCellShown)
		}
		out.Sample = append(out.Sample, row)
	}
	if !m.Complete() {
		return out, nil
	}

	seen := map[string]int{} // isi yang sama di file yang sama → occurrence berbeda
	for i := m.SkipRows; i < len(records); i++ {
		rec := records[i]
		date, ok := parseDate(cell(rec, m.DateCol), m.DateFormat, today)
		if !ok {
			out.Skipped++
			continue
		}
		if len(out.Rows) == MaxRows {
			return Parsed{}, invalidf("maksimal %d transaksi per file", MaxRows)
		}
		r := Row{Line: i + 1, Date: date, Description: description(rec, m.DescCols)}
		amount, err := m.amount(rec)
		switch {
		case err != nil:
			r.Err = "amount"
		case amount.IsZero():
			r.Err = "zero"
		case date.After(today):
			r.Err = "future"
		}
		r.Amount = amount
		base := fmt.Sprintf("%s|%s|%s", date.Format(time.DateOnly), amount.String(), normalize(r.Description))
		r.Key = rowKey(base, seen[base])
		seen[base]++
		out.Rows = append(out.Rows, r)
	}
	return out, nil
}

// rowKey: 24 hex pertama sha256(isi | occurrence). Occurrence membedakan dua kopi Rp 18.000 di hari
// yang sama dalam satu file, tapi file yang sama diunggah ulang menghasilkan key yang sama.
func rowKey(base string, occurrence int) string {
	sum := sha256.Sum256([]byte(base + "|" + strconv.Itoa(occurrence)))
	return hex.EncodeToString(sum[:12])
}

func readAll(content, delim string) ([][]string, error) {
	r := csv.NewReader(strings.NewReader(content))
	r.Comma = delimiters[delim]
	r.FieldsPerRecord = -1 // mutasi bank sering punya baris judul dengan jumlah kolom berbeda
	r.LazyQuotes = true
	var out [][]string
	for {
		rec, err := r.Read()
		if err == io.EOF {
			return out, nil
		}
		if err != nil {
			return nil, invalidf("CSV tidak terbaca: %v", err)
		}
		if len(out) == MaxRows+100 {
			return nil, invalidf("maksimal %d transaksi per file", MaxRows)
		}
		out = append(out, rec)
	}
}

// sniffDelimiter: pemisah yang paling sering muncul di 10 baris pertama (di luar tanda kutip).
func sniffDelimiter(content string) string {
	best, bestN := "comma", -1
	for _, d := range []string{"comma", "semicolon", "tab"} {
		n, lines := 0, 0
		for line := range strings.Lines(content) {
			if lines == 10 {
				break
			}
			lines++
			inQuote := false
			for _, ch := range line {
				switch {
				case ch == '"':
					inQuote = !inQuote
				case !inQuote && ch == delimiters[d]:
					n++
				}
			}
		}
		if n > bestN {
			best, bestN = d, n
		}
	}
	return best
}

func cell(rec []string, col *int) string {
	if col == nil || *col >= len(rec) {
		return ""
	}
	return clean(rec[*col])
}

// clean: buang spasi dan apostrof pembuka (KlikBCA menulis '01/11 supaya Excel tidak mengubahnya).
func clean(s string) string {
	return strings.TrimPrefix(strings.TrimSpace(s), "'")
}

func description(rec []string, cols []int) string {
	parts := make([]string, 0, len(cols))
	for _, c := range cols {
		if v := cell(rec, &c); v != "" {
			parts = append(parts, v)
		}
	}
	return truncate(strings.Join(strings.Fields(strings.Join(parts, " ")), " "), maxDescRunes)
}

func truncate(s string, n int) string {
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	return string([]rune(s)[:n])
}

var months = map[string]time.Month{
	"jan": 1, "feb": 2, "peb": 2, "mar": 3, "apr": 4, "may": 5, "mei": 5, "jun": 6, "jul": 7,
	"aug": 8, "agu": 8, "agt": 8, "sep": 9, "oct": 10, "okt": 10, "nov": 11, "dec": 12, "des": 12,
}

func parseDate(s string, f DateFormat, today time.Time) (time.Time, bool) {
	if f == "" {
		f = DMY
	}
	parts := strings.FieldsFunc(s, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
	need := 3
	if f == DM {
		need = 2
	}
	if len(parts) < need {
		return time.Time{}, false
	}
	var d, m, y string
	switch f {
	case DMY:
		d, m, y = parts[0], parts[1], parts[2]
	case YMD:
		y, m, d = parts[0], parts[1], parts[2]
	case MDY:
		m, d, y = parts[0], parts[1], parts[2]
	case DM:
		d, m = parts[0], parts[1]
	}
	day, err := strconv.Atoi(d)
	if err != nil {
		return time.Time{}, false
	}
	month, ok := parseMonth(m)
	if !ok {
		return time.Time{}, false
	}
	year := today.Year()
	if y != "" {
		if year, err = strconv.Atoi(y); err != nil {
			return time.Time{}, false
		}
		if len(y) == 2 {
			year += 2000
		}
	}
	if year < 1990 || year > 2100 || day < 1 || day > 31 {
		return time.Time{}, false
	}
	t := time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
	if t.Day() != day { // 31/02 dll.
		return time.Time{}, false
	}
	if f == DM && t.After(today) {
		t = t.AddDate(-1, 0, 0)
	}
	return t, true
}

func parseMonth(s string) (time.Month, bool) {
	if n, err := strconv.Atoi(s); err == nil {
		return time.Month(n), n >= 1 && n <= 12
	}
	if len(s) < 3 {
		return 0, false
	}
	m, ok := months[strings.ToLower(s[:3])]
	return m, ok
}

func (m Mapping) amount(rec []string) (decimal.Decimal, error) {
	var v decimal.Decimal
	if m.AmountCol != nil {
		a, err := parseAmount(cell(rec, m.AmountCol), m.DecimalSep)
		if err != nil {
			return decimal.Zero, err
		}
		v = a
		if m.SignCol != nil {
			switch out, ok := signWord(cell(rec, m.SignCol)); {
			case ok && out:
				v = v.Abs().Neg()
			case ok:
				v = v.Abs()
			}
		}
	} else {
		debit, credit := cell(rec, m.DebitCol), cell(rec, m.CreditCol)
		d, err := parseAmountOrEmpty(debit, m.DecimalSep)
		if err != nil {
			return decimal.Zero, err
		}
		c, err := parseAmountOrEmpty(credit, m.DecimalSep)
		if err != nil {
			return decimal.Zero, err
		}
		v = c.Abs().Sub(d.Abs())
	}
	if m.Invert {
		v = v.Neg()
	}
	return v, nil
}

// signWord: true = uang keluar (DB/D/Debit), false = masuk (CR/C/K/Kredit). ok false = tidak dikenal.
func signWord(s string) (out, ok bool) {
	switch strings.ToUpper(strings.TrimSpace(s)) {
	case "DB", "D", "DR", "DEBIT", "DEBET":
		return true, true
	case "CR", "C", "K", "KR", "CREDIT", "KREDIT":
		return false, true
	}
	return false, false
}

func parseAmountOrEmpty(s, sep string) (decimal.Decimal, error) {
	if strings.Trim(s, " -") == "" {
		return decimal.Zero, nil
	}
	return parseAmount(s, sep)
}

// parseAmount: "1,234,567.89", "1.234.567,89", "Rp 50.000", "(25,000.00)", "50,000.00 DB", "-18000".
// sep = pemisah desimal; kosong = tebak dari karakter terakhir (titik/koma diikuti 1–2 digit).
func parseAmount(s, sep string) (decimal.Decimal, error) {
	s = strings.ToUpper(strings.TrimSpace(s))
	neg := false
	for _, suffix := range []string{"DB", "DR", "CR", "D", "K", "C"} {
		if rest, ok := strings.CutSuffix(s, suffix); ok && rest != "" && !unicode.IsLetter(rune(rest[len(rest)-1])) {
			out, _ := signWord(suffix)
			neg = out
			s = strings.TrimSpace(rest)
			break
		}
	}
	if strings.HasPrefix(s, "(") && strings.HasSuffix(s, ")") {
		neg, s = true, s[1:len(s)-1]
	}
	s = strings.NewReplacer("RP", "", "IDR", "", " ", "", " ", "", "+", "").Replace(s)
	if strings.HasSuffix(s, "-") {
		neg, s = !neg, strings.TrimSuffix(s, "-")
	}
	if strings.HasPrefix(s, "-") {
		neg, s = !neg, strings.TrimPrefix(s, "-")
	}
	if sep == "" {
		sep = guessDecimalSep(s)
	}
	thousands := ","
	if sep == "," {
		thousands = "."
	}
	s = strings.ReplaceAll(s, thousands, "")
	s = strings.Replace(s, sep, ".", 1)
	if s == "" || strings.Trim(s, "0123456789.") != "" || strings.Count(s, ".") > 1 {
		return decimal.Zero, invalidf("nominal tidak terbaca")
	}
	v, err := decimal.NewFromString(s)
	if err != nil {
		return decimal.Zero, invalidf("nominal tidak terbaca")
	}
	if neg {
		v = v.Neg()
	}
	return v, nil
}

func guessDecimalSep(s string) string {
	i := strings.LastIndexAny(s, ".,")
	if i < 0 {
		return "."
	}
	if digits := len(s) - i - 1; digits >= 1 && digits <= 2 {
		return s[i : i+1]
	}
	// "50.000" / "50,000": tiga digit sesudahnya = pemisah ribuan, jadi desimalnya yang lain.
	if s[i] == '.' {
		return ","
	}
	return "."
}

// normalize: keterangan tanpa angka & tanda baca, huruf kecil. Dipakai untuk key dan saran kategori
// (nomor referensi di keterangan bank berubah tiap transaksi, nama merchant tidak).
func normalize(s string) string {
	var b bytes.Buffer
	space := true
	for _, r := range strings.ToLower(s) {
		if unicode.IsLetter(r) {
			b.WriteRune(r)
			space = false
		} else if !space {
			b.WriteByte(' ')
			space = true
		}
	}
	return strings.TrimSpace(b.String())
}
