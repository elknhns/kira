import type { NextConfig } from "next";
import { withSentryConfig } from "@sentry/nextjs/config";
import createNextIntlPlugin from "next-intl/plugin";

const nextConfig: NextConfig = {
  cacheComponents: true,
  // Default-nya kiri bawah, menutupi tombol bahasa & tema di sidebar.
  devIndicators: { position: "bottom-right" },
  // Impor mutasi mengirim isi CSV (maks. 1 MB) lewat server action; default Next 1 MB pas-pasan.
  experimental: { serverActions: { bodySizeLimit: "2mb" } },
  partialPrefetching: true,
  transpilePackages: ["@kira/api-client"],
  turbopack: {
    rules: {
      "*.css": {
        loaders: ["@tailwindcss/turbopack"],
        as: "*.css",
      },
    },
  },
};

// Source map diunggah ke Sentry hanya bila SENTRY_AUTH_TOKEN ada (diisi integrasi Vercel); lokal & CI dilewati.
export default withSentryConfig(createNextIntlPlugin("./i18n/request.ts")(nextConfig), {
  org: process.env.SENTRY_ORG,
  project: process.env.SENTRY_PROJECT,
  authToken: process.env.SENTRY_AUTH_TOKEN,
  silent: !process.env.CI,
  telemetry: false,
  widenClientFileUpload: true,
  sourcemaps: { disable: !process.env.SENTRY_AUTH_TOKEN },
});
