import { defineConfig, devices } from "@playwright/test";

// Smoke test terhadap app yang sudah berjalan (lokal, CI, atau situs live):
//   PLAYWRIGHT_BASE_URL=https://kira-nine-cyan.vercel.app pnpm --filter web e2e
// Butuh Go API + database ber-seed Raka di belakangnya.
export default defineConfig({
  testDir: "e2e",
  timeout: 30_000,
  expect: { timeout: 10_000 },
  retries: process.env.CI ? 1 : 0,
  reporter: process.env.CI ? [["github"], ["list"]] : "list",
  use: {
    baseURL: process.env.PLAYWRIGHT_BASE_URL ?? "http://localhost:3000",
    trace: "retain-on-failure",
  },
  // Lokal boleh memakai Chrome yang sudah terpasang: PLAYWRIGHT_CHANNEL=chrome. CI memakai Chromium bawaan Playwright.
  projects: [
    // Target utama: layar HP (TD §11). Desktop memastikan layout 2 kolom tidak rusak.
    { name: "mobile", use: { ...devices["Pixel 7"], channel: process.env.PLAYWRIGHT_CHANNEL || undefined } },
    { name: "desktop", use: { ...devices["Desktop Chrome"], viewport: { width: 1280, height: 800 }, channel: process.env.PLAYWRIGHT_CHANNEL || undefined } },
  ],
});
