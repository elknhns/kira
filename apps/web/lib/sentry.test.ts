import * as Sentry from "@sentry/nextjs";
import { afterAll, beforeAll, expect, test } from "vitest";
import { SENTRY_PRIVACY } from "./sentry";

// Halaman /privacy menjanjikan laporan error tanpa data user, isi chat, atau isi form. Test ini
// memakai SDK asli dan membaca seluruh envelope yang akan dikirim.
const ID = "7b0c1f5e-3f7a-4a53-9d59-0a4f5f1c2d3e";
const sent: string[] = [];

beforeAll(() => {
  Sentry.init({
    dsn: "https://public@example.com/1",
    ...SENTRY_PRIVACY,
    tracesSampleRate: 0,
    transport: (o: Parameters<typeof Sentry.createTransport>[0]) => Sentry.createTransport(o, async (req) => {
      sent.push(typeof req.body === "string" ? req.body : new TextDecoder().decode(req.body));
      return { statusCode: 200 };
    }),
  });
});
afterAll(() => Sentry.close());

test("error di server Next.js terkirim tanpa data user", async () => {
  // Seperti app/api/chat/route.ts saat pemeriksa angka menandai jawaban.
  console.warn(JSON.stringify({ msg: "kira: angka tidak terverifikasi", unverified: ["Rp12.345.678"] }));
  Sentry.captureRequestError(
    new Error(`gagal memuat "Tabungan Rahasia" ${ID} saldo 7654321.50`),
    {
      path: `/id/accounts/${ID}?q=warung-rahasia`,
      method: "GET",
      headers: { cookie: "sesi=cookie-rahasia", "x-forwarded-for": "203.0.113.7", "x-vercel-ip-city": "Bandung", "user-agent": "PerambanUser/1" },
    },
    { routerKind: "App Router", routePath: "/[locale]/accounts/[id]", routeType: "render" },
  );
  await Sentry.flush(2000);

  // Potongan kode sumber di stack trace memuat literal test ini, bukan data: buang sebelum memeriksa.
  const source = new Set(["context_line", "pre_context", "post_context"]);
  const events = sent.flatMap((e) => e.split("\n")).filter(Boolean).map((line) => JSON.parse(line, (k, v) => (source.has(k) ? undefined : v)));
  const body = JSON.stringify(events);
  expect(body).toContain("gagal memuat");
  expect(body).toContain("/[locale]/accounts/[id]");
  expect(body).toContain("sentry.test.ts");
  const leaked = [ID, "12.345.678", "7654321", "Rahasia", "warung-rahasia", "cookie-rahasia", "203.0.113.7", "Bandung", "PerambanUser"].filter((s) => body.includes(s));
  expect(leaked).toEqual([]);
});
