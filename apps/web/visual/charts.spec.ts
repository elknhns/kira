import { expect, test } from "@playwright/test";

// Story yang dipotret. Play function (hover → tooltip) ikut jalan, jadi tooltip juga terjaga.
const STORIES = [
  "charts--net-worth",
  "charts--projection",
  "charts--monte-carlo-fan",
  "charts--fan-without-expected",
  "charts--cashflow",
  "kira-healthcard--mixed-zones",
] as const;

for (const theme of ["light", "dark"] as const) {
  for (const id of STORIES) {
    test(`${id} (${theme})`, async ({ page }) => {
      await page.goto(`/iframe.html?id=${id}&viewMode=story&globals=theme:${theme}`);
      await expect(page.locator("html")).toHaveAttribute("data-theme", theme);
      const root = page.locator("#storybook-root");
      await expect(root.locator("svg, section").first()).toBeVisible();
      await page.evaluate(() => document.fonts.ready);
      await expect(root).toHaveScreenshot(`${id}-${theme}.png`);
    });
  }
}
