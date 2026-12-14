import { appendFileSync } from "node:fs";
import { expect, test } from "@playwright/test";

// INP "baik" menurut web.dev: ≤ 200 ms. Budget ini dicek dengan CPU 4× lebih lambat.
const INP_BUDGET_MS = 200;
const CPU_SLOWDOWN = 4;
const PRESSES = 25;

declare global {
  interface Window { __interactions: Map<number, number> }
}

test(`simulator slider INP ≤ ${INP_BUDGET_MS} ms at ${CPU_SLOWDOWN}× CPU slowdown`, async ({ page }) => {
  // Event Timing API: durasi tiap interaksi = input delay + proses + sampai frame berikutnya dilukis.
  await page.addInitScript(() => {
    window.__interactions = new Map();
    new PerformanceObserver((list) => {
      // interactionId belum ada di lib.dom TypeScript.
      for (const e of list.getEntries() as (PerformanceEventTiming & { interactionId?: number })[]) {
        if (!e.interactionId) continue;
        window.__interactions.set(e.interactionId, Math.max(window.__interactions.get(e.interactionId) ?? 0, e.duration));
      }
    }).observe({ type: "event", durationThreshold: 16, buffered: true } as PerformanceObserverInit);
  });

  await page.goto("/id/simulate");
  const slider = page.getByRole("slider").first();
  await expect(page.getByRole("img", { name: /^Dana likuid/ }).first().locator("svg")).toBeVisible(); // engine WASM siap

  const cdp = await page.context().newCDPSession(page);
  await cdp.send("Emulation.setCPUThrottlingRate", { rate: CPU_SLOWDOWN });

  await slider.focus();
  for (let i = 0; i < PRESSES; i++) {
    await page.keyboard.press(i % 2 ? "ArrowLeft" : "ArrowRight");
    await page.waitForTimeout(60);
  }
  await page.waitForTimeout(500);

  const durations = await page.evaluate(() => [...window.__interactions.values()].sort((a, b) => a - b));
  // INP ≈ interaksi terlama (untuk < 50 interaksi, web-vitals memakai nilai maksimum).
  const inp = durations.at(-1) ?? 0;
  const p50 = durations[Math.floor(durations.length / 2)] ?? 0;
  const line = `INP slider simulator (CPU ${CPU_SLOWDOWN}×, ${durations.length} interaksi ≥ 16 ms dari ${PRESSES}): ${Math.round(inp)} ms, median ${Math.round(p50)} ms (budget ${INP_BUDGET_MS} ms)`;
  console.log(line);
  if (process.env.GITHUB_STEP_SUMMARY) appendFileSync(process.env.GITHUB_STEP_SUMMARY, `- ${line}\n`);
  expect(inp).toBeLessThanOrEqual(INP_BUDGET_MS);
});
