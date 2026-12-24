package httpapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/getsentry/sentry-go"
	sentryhttp "github.com/getsentry/sentry-go/http"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

// Kebijakan privasi menjanjikan laporan error tanpa data user. Test ini mengirim request penuh
// data sensitif palsu lewat middleware yang sama dengan produksi, lalu membaca event utuhnya.
func TestSentryEventsCarryNoUserData(t *testing.T) {
	const (
		id    = "7b0c1f5e-3f7a-4a53-9d59-0a4f5f1c2d3e"
		route = "/v1/accounts/{id}"
	)
	// Pesan seperti yang dibuat trigger 00001_init.sql dan modul profile.
	leaky := fmt.Errorf("profile: amplop %q: %w", `Tabungan "Rahasia" Nikah`,
		errors.New("buku jurnal dan buku amplop user "+id+" tidak cocok (amplop 12345678.90, pool -7654321)"))

	cases := map[string]struct {
		fail func(w http.ResponseWriter, r *http.Request)
		keep []string
	}{
		"error 5xx":    {func(w http.ResponseWriter, r *http.Request) { writeError(w, r, leaky) }, []string{"tidak cocok", "sentry_test.go"}},
		"panic error":  {func(http.ResponseWriter, *http.Request) { panic(leaky) }, []string{"tidak cocok", "sentry_test.go"}},
		"panic string": {func(http.ResponseWriter, *http.Request) { panic(leaky.Error()) }, []string{"tidak cocok"}}, // SDK tidak memberi stack untuk panic string
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			transport := &sentry.MockTransport{}
			opts := SentryOptions("https://public@example.com/1", "test", "abc")
			opts.Transport = transport
			client, err := sentry.NewClient(opts)
			if err != nil {
				t.Fatal(err)
			}
			hub := sentry.NewHub(client, sentry.NewScope())

			r := chi.NewRouter()
			r.Use(middleware.RequestID, middleware.Recoverer, sentryhttp.New(sentryhttp.Options{Repanic: true}).Handle)
			r.Post(route, func(w http.ResponseWriter, r *http.Request) {
				_, _ = io.ReadAll(r.Body)
				c.fail(w, r)
			})
			req := httptest.NewRequest("POST", "/v1/accounts/"+id+"?q=warung-rahasia&month=2026-12", strings.NewReader(`{"memo":"isi-body"}`))
			for k, v := range map[string]string{
				"Authorization": "Bearer jwt-rahasia", "Cookie": "sesi=cookie-rahasia", "Content-Type": "application/json",
				"X-Forwarded-For": "203.0.113.7", "X-Vercel-Ip-City": "Bandung", "User-Agent": "PerambanUser/1", "Idempotency-Key": "kunci-idem",
			} {
				req.Header.Set(k, v)
			}
			req.RemoteAddr = "203.0.113.7:5555"
			r.ServeHTTP(httptest.NewRecorder(), req.WithContext(sentry.SetHubOnContext(req.Context(), hub)))

			events := transport.Events()
			if len(events) != 1 {
				t.Fatalf("jumlah event = %d, harus 1", len(events))
			}
			raw, err := json.Marshal(events[0])
			if err != nil {
				t.Fatal(err)
			}
			body := string(raw)
			for _, secret := range []string{
				id, "warung-rahasia", "2026-12&", "month=", "isi-body", "jwt-rahasia", "cookie-rahasia", "203.0.113.7",
				"Bandung", "PerambanUser", "kunci-idem", "Rahasia", "Nikah", "12345678", "7654321",
			} {
				if strings.Contains(body, secret) {
					t.Errorf("event memuat %q", secret)
				}
			}
			// Tetap berguna untuk mencari sebabnya.
			for _, want := range append(c.keep, route, "request_id") {
				if !strings.Contains(body, want) {
					t.Errorf("event tidak memuat %q", want)
				}
			}
			if t.Failed() {
				t.Log(body)
			}
		})
	}
}

func TestScrubTextKeepsSQLState(t *testing.T) {
	got := scrubText(`ERROR: invalid input syntax for type numeric: "Rp 5.000" (SQLSTATE 22P02)`)
	if want := `ERROR: invalid input syntax for type numeric: … (SQLSTATE 22P02)`; got != want {
		t.Errorf("scrubText = %q, harus %q", got, want)
	}
}
