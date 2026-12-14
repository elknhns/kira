// Error monitoring di browser (TD §15). DSN diisi integrasi Sentry di Vercel Marketplace; tanpa DSN
// kode ini hilang saat build (NEXT_PUBLIC_* di-inline).
//
// SDK Sentry (~60 KB) baru dimuat saat error pertama terjadi, supaya tidak menambah JS setiap halaman
// (budget Lighthouse di perf/lighthouserc.json). Hanya error: tanpa tracing, replay, atau data pribadi.
const dsn = process.env.NEXT_PUBLIC_SENTRY_DSN;

if (dsn) {
  let sdk: Promise<typeof import("@sentry/nextjs")> | undefined;
  const load = () =>
    (sdk ??= Promise.all([import("@sentry/nextjs"), import("@/lib/sentry")]).then(([Sentry, { SENTRY_DATA_COLLECTION }]) => {
      Sentry.init({
        dsn,
        environment: process.env.NEXT_PUBLIC_VERCEL_ENV ?? "development",
        release: process.env.NEXT_PUBLIC_VERCEL_GIT_COMMIT_SHA,
        dataCollection: SENTRY_DATA_COLLECTION,
        tracesSampleRate: 0,
        // Error global sudah ditangkap listener di bawah; tanpa ini error yang sama terkirim dua kali.
        integrations: (defaults) => defaults.filter((i) => i.name !== "GlobalHandlers"),
      });
      return Sentry;
    }));
  const report = (error: unknown) => void load().then((Sentry) => Sentry.captureException(error));
  // React 19 melaporkan error render yang tidak tertangkap lewat reportError → event "error".
  addEventListener("error", (e) => report(e.error ?? e.message));
  addEventListener("unhandledrejection", (e) => report(e.reason));
}
