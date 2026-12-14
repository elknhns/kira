// Command api menjalankan Kira API sebagai server HTTP biasa (lokal atau container).
package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/getsentry/sentry-go"

	"kira/services/api/internal/app"
	"kira/services/api/internal/platform"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))
	cfg, err := platform.LoadConfig()
	if err != nil {
		slog.Error("konfigurasi", "err", err)
		os.Exit(1)
	}
	// Tanpa DSN, sentry.Init tetap aman: event dibuang (client no-op).
	if err := sentry.Init(sentry.ClientOptions{
		Dsn: cfg.SentryDSN, Environment: cfg.SentryEnv, Release: cfg.SentryRelease, ServerName: "kira-api",
		SendDefaultPII: false, // header & IP tidak dikirim (TD §14)
	}); err != nil {
		slog.Warn("sentry tidak aktif", "err", err)
	}
	defer sentry.Flush(2 * time.Second)
	a, err := app.New(context.Background(), cfg)
	if err != nil {
		slog.Error("start", "err", err)
		os.Exit(1)
	}
	defer a.DB.Close()
	slog.Info("Kira API jalan", "addr", cfg.Addr)
	srv := &http.Server{Addr: cfg.Addr, Handler: a.Handler, ReadHeaderTimeout: 5 * time.Second}
	if err := srv.ListenAndServe(); err != nil {
		slog.Error("server berhenti", "err", err)
		os.Exit(1)
	}
}
