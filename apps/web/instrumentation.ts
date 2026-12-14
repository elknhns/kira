import * as Sentry from "@sentry/nextjs";
import { SENTRY_DATA_COLLECTION } from "@/lib/sentry";

// Error monitoring di server Next.js (route handler, RSC, proxy). Lihat instrumentation-client.ts.
export function register() {
  const dsn = process.env.SENTRY_DSN ?? process.env.NEXT_PUBLIC_SENTRY_DSN;
  Sentry.init({
    dsn,
    enabled: Boolean(dsn),
    environment: process.env.VERCEL_ENV ?? "development",
    release: process.env.VERCEL_GIT_COMMIT_SHA,
    dataCollection: SENTRY_DATA_COLLECTION,
    tracesSampleRate: 0,
  });
}

export const onRequestError = Sentry.captureRequestError;
