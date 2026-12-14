import { defineConfig, devices } from "@playwright/test";

// Budget performa interaksi (TD §13): INP slider simulator dengan CPU diperlambat 4× (HP menengah).
// Jalan ke app yang sudah berjalan, seperti e2e. Lokal: PLAYWRIGHT_CHANNEL=chrome.
export default defineConfig({
  testDir: ".",
  testMatch: "*.perf.ts",
  timeout: 60_000,
  retries: process.env.CI ? 1 : 0,
  reporter: "list",
  use: {
    ...devices["Pixel 7"],
    baseURL: process.env.PLAYWRIGHT_BASE_URL ?? "http://localhost:3000",
    channel: process.env.PLAYWRIGHT_CHANNEL || undefined,
  },
});
