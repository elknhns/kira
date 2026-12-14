package platform

import "testing"

func TestSentryDSNFallsBackToPublicDSN(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://x")
	t.Setenv("DEMO_USER_ID", "00000000-0000-4000-8000-00000000a1ca")
	t.Setenv("SENTRY_DSN", "")
	t.Setenv("NEXT_PUBLIC_SENTRY_DSN", "https://public@sentry.test/1")
	cfg, err := LoadConfig()
	if err != nil || cfg.SentryDSN != "https://public@sentry.test/1" {
		t.Fatalf("dsn=%q err=%v, mau fallback ke NEXT_PUBLIC_SENTRY_DSN", cfg.SentryDSN, err)
	}
	t.Setenv("SENTRY_DSN", "https://server@sentry.test/2")
	if cfg, _ = LoadConfig(); cfg.SentryDSN != "https://server@sentry.test/2" {
		t.Fatalf("dsn=%q, SENTRY_DSN harus didahulukan", cfg.SentryDSN)
	}
}
