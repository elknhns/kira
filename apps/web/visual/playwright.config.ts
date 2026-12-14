import { defineConfig, devices } from "@playwright/test";

// Visual regression grafik (TD §13): screenshot story Storybook, terang & gelap.
// Baseline dibuat & dicek di CI (workflow Visual, container Playwright Linux), karena render font
// berbeda per OS. Baseline baru: jalankan workflow Visual dengan input "update" (lihat visual.yml).
export default defineConfig({
  testDir: ".",
  snapshotPathTemplate: "{testDir}/__screenshots__/{arg}{ext}",
  timeout: 30_000,
  retries: 0,
  reporter: process.env.CI ? [["github"], ["list"], ["html", { open: "never", outputFolder: "report" }]] : [["list"], ["html", { open: "never", outputFolder: "report" }]],
  outputDir: "results",
  expect: {
    // Sedikit toleransi untuk anti-aliasing; perubahan bentuk grafik tetap tertangkap.
    toHaveScreenshot: { maxDiffPixelRatio: 0.002, animations: "disabled", caret: "hide" },
  },
  use: { ...devices["Desktop Chrome"], viewport: { width: 760, height: 600 }, baseURL: "http://localhost:6007" },
  webServer: {
    command: "node visual/serve.mjs",
    url: "http://localhost:6007/iframe.html",
    reuseExistingServer: !process.env.CI,
    cwd: "..",
  },
});
