package httpapi

import (
	"regexp"

	"github.com/getsentry/sentry-go"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

// SentryOptions adalah konfigurasi Sentry untuk Go API: hanya jenis error, stack trace, pola route,
// dan request ID yang dikirim (TD §14, dijanjikan di halaman /privacy). Pesan error lengkap ada di
// log; cocokkan lewat request_id.
func SentryOptions(dsn, env, release string) sentry.ClientOptions {
	off := &sentry.KeyValueCollectionBehavior{Mode: sentry.CollectionOff}
	return sentry.ClientOptions{
		Dsn: dsn, Environment: env, Release: release, ServerName: "kira-api",
		// Bukan SendDefaultPII: false, karena mode itu masih mengirim query string dan sebagian header.
		DataCollection: &sentry.DataCollection{
			UserInfo:    sentry.Set(false),
			Cookies:     off,
			HTTPHeaders: &sentry.HeaderCollectionConfig{Request: off, Response: off},
			HTTPBodies:  []sentry.BodyType{}, // nil berarti "kirim semua"
			QueryParams: off,
		},
		BeforeSend: scrubEvent,
	}
}

func scrubEvent(e *sentry.Event, hint *sentry.EventHint) *sentry.Event {
	if e.Tags == nil {
		e.Tags = map[string]string{}
	}
	// Panic tidak lewat captureError, jadi tag-nya diambil dari context request.
	if hint != nil && hint.Context != nil {
		if rc := chi.RouteContext(hint.Context); rc != nil {
			e.Tags["route"] = rc.RoutePattern()
		}
		if id := middleware.GetReqID(hint.Context); id != "" {
			e.Tags["request_id"] = id
		}
	}
	// URL dan nama transaksi memuat path mentah (ID akun, amplop, jurnal): pakai pola route.
	e.Transaction = e.Tags["route"]
	if e.Request != nil {
		e.Request = &sentry.Request{Method: e.Request.Method}
	}
	e.Message = scrubText(e.Message)
	for i := range e.Exception {
		e.Exception[i].Value = scrubText(e.Exception[i].Value)
	}
	return e
}

var (
	sqlState   = regexp.MustCompile(`\(SQLSTATE \w{5}\)`)
	userValues = regexp.MustCompile(`\(SQLSTATE \w{5}\)` + // dipertahankan
		`|"(?:\\.|[^"\\])*"` + // nama buatan user (%q) dan nilai yang dikutip Postgres
		`|[0-9a-fA-F]{8}(?:-[0-9a-fA-F]{4}){3}-[0-9a-fA-F]{12}` + // UUID
		`|\d[\d.,]*`) // nominal, tanggal
)

// scrubText menyamarkan nilai di pesan error: trigger ledger menulis user ID dan saldo ke pesannya,
// dan modul seperti profile menulis nama akun atau amplop buatan user.
func scrubText(s string) string {
	return userValues.ReplaceAllStringFunc(s, func(m string) string {
		if sqlState.MatchString(m) {
			return m
		}
		return "…"
	})
}
