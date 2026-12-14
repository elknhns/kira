package market

import (
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/shopspring/decimal"

	"kira/services/api/internal/market/store"
)

// ECBDailyURL: kurs referensi harian ECB (EUR-based), terbit ±16.00 CET di hari kerja TARGET.
const ECBDailyURL = "https://www.ecb.europa.eu/stats/eurofxref/eurofxref-daily.xml"

// ECBSource ditulis di fx_rates.source. USD/IDR bukan angka asli ECB, melainkan hitung
// silang dari dua kurs EUR, dan ketentuan ECB meminta angka turunan ditandai begitu.
const ECBSource = "ECB (hitung silang EUR)"

const userAgent = "KiraBot/1.0 (personal finance demo; reads headlines only)"

var httpClient = &http.Client{Timeout: 15 * time.Second}

func fetch(ctx context.Context, rawURL string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", userAgent)
	res, err := httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("market: %s membalas %d", rawURL, res.StatusCode)
	}
	return io.ReadAll(io.LimitReader(res.Body, 2<<20))
}

// ECBRates adalah satu terbitan kurs ECB: tanggal + kurs per EUR.
type ECBRates struct {
	Date  time.Time
	Rates map[string]decimal.Decimal // mis. USD → 1.0820, IDR → 19898.95 (per 1 EUR)
}

// ParseECB membaca eurofxref-daily.xml.
func ParseECB(b []byte) (ECBRates, error) {
	var doc struct {
		Cube struct {
			Cube []struct {
				Time string `xml:"time,attr"`
				Cube []struct {
					Currency string `xml:"currency,attr"`
					Rate     string `xml:"rate,attr"`
				} `xml:"Cube"`
			} `xml:"Cube"`
		} `xml:"Cube"`
	}
	if err := xml.Unmarshal(b, &doc); err != nil {
		return ECBRates{}, fmt.Errorf("market: XML ECB tidak terbaca: %w", err)
	}
	if len(doc.Cube.Cube) == 0 {
		return ECBRates{}, errors.New("market: XML ECB tanpa data")
	}
	day := doc.Cube.Cube[0]
	date, err := time.Parse(time.DateOnly, day.Time)
	if err != nil {
		return ECBRates{}, fmt.Errorf("market: tanggal ECB %q: %w", day.Time, err)
	}
	out := ECBRates{Date: date, Rates: map[string]decimal.Decimal{}}
	for _, c := range day.Cube {
		r, err := decimal.NewFromString(c.Rate)
		if err != nil || !r.IsPositive() {
			return ECBRates{}, fmt.Errorf("market: kurs ECB %s = %q tidak valid", c.Currency, c.Rate)
		}
		out.Rates[c.Currency] = r
	}
	return out, nil
}

// Cross menghitung kurs base→quote dari kurs per EUR: (quote/EUR) ÷ (base/EUR), 6 desimal.
func (e ECBRates) Cross(base, quote string) (decimal.Decimal, error) {
	b, okB := e.Rates[base]
	q, okQ := e.Rates[quote]
	if !okB || !okQ {
		return decimal.Zero, fmt.Errorf("%w: ECB tidak memuat %s atau %s", ErrRateUnavailable, base, quote)
	}
	return q.DivRound(b, 6), nil
}

// RefreshFX mengambil kurs ECB terbaru dan menyimpan USD/IDR. Idempoten per tanggal kurs.
func (m *Market) RefreshFX(ctx context.Context) (Quote, error) {
	b, err := fetch(ctx, ECBDailyURL)
	if err != nil {
		return Quote{}, err
	}
	rates, err := ParseECB(b)
	if err != nil {
		return Quote{}, err
	}
	usdIDR, err := rates.Cross("USD", "IDR")
	if err != nil {
		return Quote{}, err
	}
	if err := m.PutRate(ctx, "USD", "IDR", rates.Date, usdIDR, ECBSource); err != nil {
		return Quote{}, err
	}
	return Quote{Rate: usdIDR, Date: rates.Date, Source: ECBSource}, nil
}

// Feed adalah satu sumber RSS.
type Feed struct {
	Source string // nama media yang ditampilkan
	URL    string
}

// Feeds: dipilih karena aktif, berbahasa Indonesia, dan menyertakan ringkasan (dicek Des 2026).
var Feeds = []Feed{
	{"Kontan", "https://keuangan.kontan.co.id/rss"},
	{"detikFinance", "https://finance.detik.com/rss"},
	{"ANTARA", "https://www.antaranews.com/rss/ekonomi-finansial.xml"},
}

type NewsItem struct {
	ID          int64
	Source      string
	URL         string
	Title       string
	Snippet     string // kosong kalau RSS tidak menyertakan ringkasan
	PublishedAt time.Time
	Tags        []string
}

const (
	maxSnippet   = 220
	itemsPerFeed = 15
)

var (
	tagRe   = regexp.MustCompile(`(?s)<[^>]*>`)
	spaceRe = regexp.MustCompile(`\s+`)
	punctRe = regexp.MustCompile(`\s+([.,;:!?])`) // "<b>KPR</b>." → "KPR ." → "KPR."
)

// cleanText membuang tag HTML & entitas, merapikan spasi, lalu memotong di batas kata.
func cleanText(s string, limit int) string {
	s = html.UnescapeString(tagRe.ReplaceAllString(s, " "))
	s = strings.TrimSpace(punctRe.ReplaceAllString(spaceRe.ReplaceAllString(s, " "), "$1"))
	if limit <= 0 || utf8.RuneCountInString(s) <= limit {
		return s
	}
	r := []rune(s)[:limit]
	cut := string(r)
	if i := strings.LastIndex(cut, " "); i > limit/2 {
		cut = cut[:i]
	}
	return strings.TrimRight(cut, " ,.;:-–") + "…"
}

var rssDateLayouts = []string{time.RFC1123Z, time.RFC1123, "Mon, 2 Jan 2006 15:04:05 -0700", "Mon, 2 Jan 2006 15:04:05 MST", time.RFC3339}

func parseRSSDate(s string) (time.Time, bool) {
	s = strings.TrimSpace(s)
	for _, l := range rssDateLayouts {
		if t, err := time.Parse(l, s); err == nil {
			return t.UTC(), true
		}
	}
	return time.Time{}, false
}

// tagRules: tag sederhana berbasis kata kunci, dipakai nanti untuk berita yang relevan dengan user.
var tagRules = []struct {
	tag      string
	keywords []string
}{
	{"bi_rate", []string{"bi rate", "bi-rate", "suku bunga acuan", "rdg bi", "rapat dewan gubernur"}},
	{"rupiah", []string{"rupiah", "kurs", "dolar as"}},
	{"kpr", []string{"kpr", "kredit pemilikan rumah", "properti"}},
	{"inflasi", []string{"inflasi"}},
	{"saham", []string{"ihsg", "saham", "bursa"}},
	{"emas", []string{"emas", "antam"}},
	{"reksa_dana", []string{"reksa dana", "reksadana"}},
	{"paylater", []string{"paylater", "pinjol", "pinjaman online"}},
}

func tagsFor(text string) []string {
	text = strings.ToLower(text)
	out := []string{}
	for _, r := range tagRules {
		for _, k := range r.keywords {
			if strings.Contains(text, k) {
				out = append(out, r.tag)
				break
			}
		}
	}
	return out
}

// ParseRSS membaca RSS 2.0 dan mengembalikan item terbaru (maksimal 15) yang punya
// judul, link http(s) dan tanggal valid.
func ParseRSS(b []byte, source string) ([]NewsItem, error) {
	var doc struct {
		Channel struct {
			Items []struct {
				Title       string `xml:"title"`
				Link        string `xml:"link"`
				Description string `xml:"description"`
				PubDate     string `xml:"pubDate"`
			} `xml:"item"`
		} `xml:"channel"`
	}
	dec := xml.NewDecoder(strings.NewReader(string(b)))
	dec.CharsetReader = func(charset string, input io.Reader) (io.Reader, error) {
		if strings.EqualFold(charset, "utf-8") {
			return input, nil
		}
		return nil, fmt.Errorf("market: charset %s tidak didukung", charset)
	}
	if err := dec.Decode(&doc); err != nil {
		return nil, fmt.Errorf("market: RSS %s tidak terbaca: %w", source, err)
	}
	var out []NewsItem
	for _, it := range doc.Channel.Items {
		title := cleanText(it.Title, 300)
		link := strings.TrimSpace(it.Link)
		u, err := url.Parse(link)
		published, ok := parseRSSDate(it.PubDate)
		if title == "" || err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" || !ok {
			continue
		}
		snippet := cleanText(it.Description, maxSnippet)
		if snippet == title {
			snippet = ""
		}
		out = append(out, NewsItem{Source: source, URL: link, Title: title, Snippet: snippet, PublishedAt: published, Tags: tagsFor(title + " " + snippet)})
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].PublishedAt.After(out[j].PublishedAt) })
	if len(out) > itemsPerFeed {
		out = out[:itemsPerFeed]
	}
	return out, nil
}

// NewsRefresh merangkum satu putaran RefreshNews: jumlah item per sumber dan error per sumber.
type NewsRefresh struct {
	Saved  map[string]int
	Errors map[string]string
}

// RefreshNews mengambil semua feed. Satu feed gagal tidak menggagalkan yang lain.
func (m *Market) RefreshNews(ctx context.Context, feeds []Feed) NewsRefresh {
	res := NewsRefresh{Saved: map[string]int{}, Errors: map[string]string{}}
	for _, f := range feeds {
		b, err := fetch(ctx, f.URL)
		if err == nil {
			var items []NewsItem
			if items, err = ParseRSS(b, f.Source); err == nil {
				err = m.PutNews(ctx, items)
				res.Saved[f.Source] = len(items)
			}
		}
		if err != nil {
			res.Errors[f.Source] = err.Error()
		}
	}
	return res
}

func (m *Market) PutNews(ctx context.Context, items []NewsItem) error {
	for _, it := range items {
		var snippet *string
		if it.Snippet != "" {
			snippet = &it.Snippet
		}
		if err := m.q.UpsertNews(ctx, store.UpsertNewsParams{Source: it.Source, Url: it.URL, Title: it.Title, Snippet: snippet, PublishedAt: it.PublishedAt, Tags: it.Tags}); err != nil {
			return err
		}
	}
	return nil
}

// News mengembalikan berita terbaru dari semua sumber.
func (m *Market) News(ctx context.Context, limit int) ([]NewsItem, error) {
	rows, err := m.q.RecentNews(ctx, int32(limit))
	if err != nil {
		return nil, err
	}
	out := make([]NewsItem, 0, len(rows))
	for _, r := range rows {
		it := NewsItem{ID: r.ID, Source: r.Source, URL: r.Url, Title: r.Title, PublishedAt: r.PublishedAt, Tags: r.Tags}
		if r.Snippet != nil {
			it.Snippet = *r.Snippet
		}
		out = append(out, it)
	}
	return out, nil
}
