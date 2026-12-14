import path from "node:path";
import { defineConfig } from "vitest/config";
import { storybookTest } from "@storybook/addon-vitest/vitest-plugin";
import { playwright } from "@vitest/browser-playwright";

// Setiap story = satu test di Chromium sungguhan: render, play function (interaction test), dan
// pemeriksaan a11y (parameters.a11y.test = "error"). Terpisah dari `pnpm test` (unit, Node).
// Lokal tanpa Chromium bawaan Playwright: PLAYWRIGHT_CHANNEL=chrome.
export default defineConfig({
  test: {
    projects: [
      {
        extends: true,
        plugins: [storybookTest({ configDir: path.join(import.meta.dirname, ".storybook") })],
        test: {
          name: "storybook",
          browser: {
            enabled: true,
            headless: true,
            provider: playwright({ launchOptions: { channel: process.env.PLAYWRIGHT_CHANNEL || undefined } }),
            instances: [{ browser: "chromium" }],
          },
        },
      },
    ],
  },
});
