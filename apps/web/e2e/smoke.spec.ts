import AxeBuilder from "@axe-core/playwright";
import { expect, test, type Page } from "@playwright/test";
import projection from "./fixtures/kira-projection.json" with { type: "json" };

// Smoke test MVP (PLAN minggu 4): setiap halaman utama terbuka di kedua bahasa dengan data
// Raka, dan tidak punya pelanggaran aksesibilitas serius/kritis menurut axe.

const PAGES = [
  { path: "", id: "Kekayaan bersih", en: "Net worth" },
  { path: "/accounts", id: "Akun", en: "Accounts" },
  { path: "/accounts?tab=debts", id: "Rasio cicilan", en: "Debt-to-income ratio" },
  { path: "/simulate", id: "Simulasi", en: "Simulate" },
  { path: "/budget", id: "Belum dialokasikan", en: "Ready to assign" },
] as const;

async function expectNoSeriousA11yIssues(page: Page) {
  const { violations } = await new AxeBuilder({ page }).withTags(["wcag2a", "wcag2aa", "wcag21aa"]).analyze();
  const serious = violations.filter((v) => v.impact === "serious" || v.impact === "critical");
  expect(serious.map((v) => `${v.id}: ${v.help} (${v.nodes.length}×)`)).toEqual([]);
}

for (const locale of ["id", "en"] as const) {
  for (const p of PAGES) {
    test(`${locale}${p.path || "/"} renders Raka's data and passes axe`, async ({ page }) => {
      const res = await page.goto(`/${locale}${p.path}`);
      expect(res?.status()).toBe(200);
      await expect(page.locator("html")).toHaveAttribute("lang", locale);
      await expect(page.getByRole("heading", { name: p[locale] }).first()).toBeVisible();
      // ErrorNote (API gagal). Bukan sekadar role=alert: route announcer Next.js juga memakainya.
      await expect(page.getByText(/belum bisa dimuat|couldn't load/)).toHaveCount(0);
      await expectNoSeriousA11yIssues(page);
    });
  }
}

// Dark mode (minggu 7): token warna dipetakan ulang, jadi kontras harus tetap lolos axe di setiap halaman.
for (const p of [...PAGES, { path: "/assistant", id: "Kira", en: "Kira" }]) {
  test(`dark mode: id${p.path || "/"} passes axe`, async ({ page }) => {
    await page.addInitScript(() => localStorage.setItem("kira-theme", "dark"));
    await page.goto(`/id${p.path}`);
    await expect(page.locator("html")).toHaveAttribute("data-theme", "dark");
    await expect(page.getByRole("heading", { name: p.id }).first()).toBeVisible();
    await expectNoSeriousA11yIssues(page);
  });
}

test("theme toggle cycles system → light → dark and survives a reload", async ({ page }) => {
  await page.emulateMedia({ colorScheme: "light" });
  await page.goto("/en/budget");
  const html = page.locator("html");
  await expect(html).toHaveAttribute("data-theme", "light");
  const toggle = page.getByRole("button", { name: /^Theme:/ }).locator("visible=true");
  await expect(toggle).toHaveAccessibleName("Theme: Match system. Switch to Light");
  await toggle.click();
  await toggle.click();
  await expect(html).toHaveAttribute("data-theme", "dark");
  await page.reload();
  await expect(html).toHaveAttribute("data-theme", "dark");
  await expect(toggle).toHaveAccessibleName("Theme: Dark. Switch to Match system");
});

for (const locale of ["id", "en"] as const) {
  test(`${locale}/about pitch page renders, links to the demo and passes axe`, async ({ page }) => {
    const res = await page.goto(`/${locale}/about`);
    expect(res?.status()).toBe(200);
    await expect(page.locator("html")).toHaveAttribute("lang", locale);
    await expect(page.getByRole("heading", { level: 1 })).toBeVisible();
    const wa = page.getByRole("link", { name: locale === "id" ? "Hubungi saya lewat WhatsApp" : "Contact me on WhatsApp" }).first();
    await expect(wa).toHaveAttribute("href", /^https:\/\/wa\.me\/\d+\?text=/);
    await expect(page.locator("#src-6")).toBeAttached();
    await expectNoSeriousA11yIssues(page);
    await page.getByRole("link", { name: locale === "id" ? "Coba demo langsung" : "Try the live demo" }).first().click();
    await expect(page).toHaveURL(new RegExp(`/${locale}$`));
  });
}

for (const locale of ["id", "en"] as const) {
  test(`${locale}/privacy policy renders with a contact link and passes axe`, async ({ page }) => {
    const res = await page.goto(`/${locale}/privacy`);
    expect(res?.status()).toBe(200);
    await expect(page.getByRole("heading", { level: 1, name: locale === "id" ? "Kebijakan privasi" : "Privacy policy" })).toBeVisible();
    const wa = page.getByRole("link", { name: locale === "id" ? "Hubungi lewat WhatsApp" : "Contact on WhatsApp" });
    await expect(wa).toHaveAttribute("href", /^https:\/\/wa\.me\/\d+\?text=/);
    await expectNoSeriousA11yIssues(page);
  });
}

test("settings in demo mode asks to sign in instead of offering export or delete", async ({ page }) => {
  await page.goto("/id/settings");
  await expect(page.getByRole("heading", { name: "Data & privasi" })).toBeVisible();
  await expect(page.getByRole("button", { name: /Hapus akun/ })).toHaveCount(0);
  await expectNoSeriousA11yIssues(page);
});

test("root redirects to a locale", async ({ page }) => {
  await page.goto("/");
  await expect(page).toHaveURL(/\/(id|en)$/);
});

test("budget dry-run shows the next payday split without writing anything", async ({ page }) => {
  await page.goto("/en/budget");
  const unassigned = await page.getByRole("heading", { name: "Ready to assign" }).locator("xpath=following-sibling::p[1]").textContent();
  await page.getByRole("button", { name: "Dry-run the next payday" }).click();
  await expect(page.getByRole("heading", { name: "Dry run: nothing has been recorded" })).toBeVisible();
  await expect(page.getByRole("button", { name: "Run rule" })).toBeDisabled();

  await page.getByLabel("Try another salary amount").fill("8000000");
  await page.getByRole("button", { name: "Calculate" }).click();
  await expect(page.getByText(/short of covering every step/)).toBeVisible();

  // Dry-run tidak mengubah apa pun: saldo Belum dialokasikan tetap sama setelah dimuat ulang.
  await page.reload();
  await expect(page.getByRole("heading", { name: "Ready to assign" }).locator("xpath=following-sibling::p[1]")).toHaveText(unassigned ?? "");
});

test("simulator runs the WASM engine and reacts to the mortgage scenario", async ({ page }) => {
  await page.goto("/en/simulate");
  await page.getByRole("button", { name: /Buy a home/ }).click();
  await expect(page).toHaveURL(/scenario=kpr/);
  // Kartu KPR hanya muncul setelah engine WASM di worker mengembalikan hasil skenario.
  await expect(page.getByText("Mortgage payment (assumed)")).toBeVisible();
  await expect(page.getByText(/Debt-to-income ratio becomes/)).toBeVisible();
});

test("simulator shows Monte Carlo chances for life scenarios and passes axe", async ({ page }) => {
  await page.goto("/id/simulate?scenario=wedding,parents&risk=high");
  const card = page.getByRole("region", { name: "Kalau pasar naik-turun" });
  // Fan chart & peluang muncul setelah 1.000 jalur Monte Carlo selesai di worker WASM.
  await expect(card.getByRole("img", { name: /Rentang dana likuid 10 tahun lagi/ })).toBeVisible();
  await expect(card.getByText(/Peluang tercapai sebelum/).first()).toBeVisible();
  await expect(card.getByRole("button", { name: /Bergejolak/ })).toHaveAttribute("aria-pressed", "true");
  await expect(page.getByRole("button", { name: /Menikah/ })).toHaveAttribute("aria-pressed", "true");
  await card.getByRole("button", { name: /Tenang/ }).click();
  await expect(page).not.toHaveURL(/risk=high/);
  await expect(page).toHaveURL(/risk=low/);
  const { violations } = await new AxeBuilder({ page }).withTags(["wcag2a", "wcag2aa", "wcag21aa"]).analyze();
  expect(violations.map((v) => `${v.id}: ${v.nodes.map((n) => n.target).join(", ")}`)).toEqual([]);
});

// Asisten Kira tanpa LLM: /api/chat dibalas stream UI-message tiruan (protokol AI SDK) berisi
// kartu proyeksi dari engine asli (fixture) dan hasil pemeriksa angka. Yang diuji: persetujuan,
// prompt awal, kartu generative UI, tautan "Buka di Simulator", peringatan angka, dan axe.
function fakeChatStream(): string {
  const view = projection;
  const chunks = [
    { type: "start", messageId: "a1", messageMetadata: { remaining: 19 } },
    { type: "start-step" },
    { type: "tool-input-available", toolCallId: "c1", toolName: "run_projection", input: { scenarios: ["kpr"] } },
    { type: "tool-output-available", toolCallId: "c1", output: { view, summary: {} } },
    { type: "finish-step" },
    { type: "start-step" },
    { type: "text-start", id: "t1" },
    { type: "text-delta", id: "t1", delta: "DP rumahmu terkumpul Agustus 2028; rumah dibeli Februari 2029." },
    { type: "text-end", id: "t1" },
    { type: "finish-step" },
    { type: "data-check", data: { unverified: ["Rp 12 juta"] } },
    { type: "finish" },
  ];
  return chunks.map((c) => `data: ${JSON.stringify(c)}\n\n`).join("") + "data: [DONE]\n\n";
}

test("assistant asks for consent, then renders a projection card from a tool result", async ({ page }) => {
  let body: { consent?: boolean; locale?: string } = {};
  await page.route("**/api/chat", async (route) => {
    body = route.request().postDataJSON();
    await route.fulfill({ status: 200, headers: { "content-type": "text/event-stream", "x-vercel-ai-ui-message-stream": "v1" }, body: fakeChatStream() });
  });
  await page.goto("/id/assistant");
  await expect(page.getByRole("heading", { name: "Sebelum mulai" })).toBeVisible();
  await expectNoSeriousA11yIssues(page);
  await page.getByRole("button", { name: "Setuju dan mulai" }).click();

  await page.getByRole("button", { name: "Kapan aku bisa DP rumah?" }).click();
  await expect(page.getByText("DP rumahmu terkumpul Agustus 2028")).toBeVisible();
  expect(body).toMatchObject({ consent: true, locale: "id" });
  await expect(page.getByRole("heading", { name: "Proyeksi dana likuid" })).toBeVisible();
  await expect(page.getByRole("img", { name: /Dana likuid, 10 tahun/ })).toBeVisible();
  await expect(page.getByRole("note")).toContainText("Rp 12 juta");
  await expect(page.getByText("Sisa 19 pesan hari ini")).toBeVisible();
  await expectNoSeriousA11yIssues(page);

  await page.getByRole("link", { name: "Buka di Simulator" }).click();
  await expect(page).toHaveURL(/\/id\/simulate\?scenario=kpr$/);
  await expect(page.getByRole("button", { name: /KPR/, pressed: true })).toBeVisible();
});

// Feedback (minggu 8): dialog bisa dipakai dengan keyboard, lolos axe, dan tersimpan di API.
// Batas 5 per pengunjung per hari: run lokal berulang boleh berakhir dengan pesan batas.
test("feedback dialog sends a rating and message", async ({ page }) => {
  await page.goto("/id/simulate?income=12000000");
  await page.getByRole("button", { name: "Kirim masukan" }).filter({ visible: true }).click();
  const dialog = page.getByRole("dialog", { name: "Masukan untuk Kira" });
  await expect(dialog).toBeVisible();
  const send = dialog.getByRole("button", { name: "Kirim", exact: true });
  await expect(send).toBeDisabled();
  await dialog.getByRole("button", { name: "Ya" }).click();
  await expect(dialog.getByRole("button", { name: "Ya" })).toHaveAttribute("aria-pressed", "true");
  await dialog.getByRole("textbox", { name: /lebih baik/ }).fill("Tes e2e");
  await expectNoSeriousA11yIssues(page);
  await send.click();
  await expect(page.getByText(/Masukanmu sudah tersimpan|Batas masukan hari ini/)).toBeVisible();
  await page.keyboard.press("Escape");
  await expect(dialog).toBeHidden();
});
