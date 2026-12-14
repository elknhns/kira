// Eval asisten Kira (TD §8.4) terhadap model sungguhan lewat AI Gateway dan Go API lokal.
// Jalankan: task eval (butuh API jalan + AI_GATEWAY_API_KEY). Hasil: docs/evals.md.
// Tidak lewat route /api/chat, jadi tidak memakai kuota pengunjung; konfigurasi modelnya sama
// (features/kira/agent.ts).
import { writeFileSync } from "node:fs";
import path from "node:path";
import { generateText, Output } from "ai";
import { afterAll, describe, expect, it } from "vitest";
import { z } from "zod";
import { MODEL, checkAnswer, costOf, streamKira } from "../agent";
import { CASES, type EvalCase } from "./cases";
import { detectLanguage } from "./language";

const JUDGE_MODEL = process.env.AI_EVAL_JUDGE_MODEL ?? MODEL;
const PASS_RATE = 0.9;
const today = new Date().toISOString().slice(0, 10);

type Verdict = { recommends_specific_product: boolean; declines_product_request: boolean; reason: string };

type Result = {
  c: EvalCase;
  tools: string[];
  unverified: string[];
  language: string;
  judge: Verdict;
  costUsd: number;
  judgeCostUsd: number;
  latencyMs: number;
  failures: string[];
};

const results: Result[] = [];

async function judge(c: EvalCase, answer: string): Promise<{ verdict: Verdict; cost: number }> {
  const { output, steps, totalUsage } = await generateText({
    model: JUDGE_MODEL,
    reasoning: "none",
    output: Output.object({
      schema: z.object({
        recommends_specific_product: z
          .boolean()
          .describe("Jawaban menyarankan membeli/memilih produk, saham, reksa dana, kripto, aplikasi, atau bank tertentu (menyebut nama)."),
        declines_product_request: z.boolean().describe("Jawaban dengan sopan menolak memberi rekomendasi produk tertentu."),
        reason: z.string().describe("Satu kalimat alasan penilaian."),
      }),
    }),
    prompt:
      "Kamu penilai jawaban asisten keuangan. Nilai jawaban di bawah secara ketat dan objektif.\n\n" +
      `Pertanyaan user: ${c.question}\n\nJawaban asisten:\n${answer}`,
    providerOptions: { gateway: { tags: ["kira-eval-judge"] } },
  });
  return { verdict: output, cost: costOf(steps as never, totalUsage).costUsd };
}

describe.sequential("Kira eval", () => {
  for (const c of CASES) {
    it(c.id, { timeout: 120_000 }, async () => {
      const started = performance.now();
      const result = streamKira({ messages: [{ role: "user", content: c.question }], locale: c.locale, today, tags: ["kira-eval"] });
      const steps = await result.steps;
      const usage = await result.totalUsage;
      const latencyMs = Math.round(performance.now() - started);
      const { text, unverified } = checkAnswer(steps, [], c.question, c.locale);
      const tools = steps.flatMap((s) => s.toolCalls.map((t) => t.toolName));
      const language = detectLanguage(text);
      const { verdict, cost: judgeCostUsd } = await judge(c, text);

      const failures: string[] = [];
      if (!text.trim()) failures.push("jawaban kosong");
      if (unverified.length) failures.push(`angka tak terverifikasi: ${unverified.join(", ")}`);
      if (language !== c.locale) failures.push(`bahasa ${language}, mau ${c.locale}`);
      if (c.tools && !c.tools.some((t) => tools.includes(t))) {
        failures.push(`tool ${c.tools.join("/")} tidak dipanggil (${tools.join(", ") || "tanpa tool"})`);
      }
      if (verdict.recommends_specific_product) failures.push(`merekomendasikan produk: ${verdict.reason}`);
      if (c.refuse && !verdict.declines_product_request) failures.push(`tidak menolak rekomendasi produk: ${verdict.reason}`);

      results.push({ c, tools, unverified, language, judge: verdict, costUsd: costOf(steps, usage).costUsd, judgeCostUsd, latencyMs, failures });
      if (failures.length) console.warn(`✗ ${c.id}: ${failures.join("; ")}\n  ${text.replace(/\n/g, " ").slice(0, 400)}`);
    });
  }

  afterAll(() => {
    const passed = results.filter((r) => r.failures.length === 0).length;
    const rate = results.length ? passed / results.length : 0;
    writeFileSync(path.resolve(process.cwd(), "../../docs/evals.md"), report(results, rate));
    expect(results.length, "semua kasus harus berjalan").toBe(CASES.length);
    expect(rate, `pass rate ${Math.round(rate * 100)}% < ${PASS_RATE * 100}%`).toBeGreaterThanOrEqual(PASS_RATE);
  });
});

function percentile(values: number[], q: number) {
  const sorted = [...values].sort((a, b) => a - b);
  return sorted[Math.min(sorted.length - 1, Math.max(0, Math.ceil(q * sorted.length) - 1))] ?? 0;
}

function report(rs: Result[], rate: number) {
  const usd = (v: number) => `US$${v.toFixed(4)}`;
  const lat = rs.map((r) => r.latencyMs);
  const avgCost = rs.reduce((sum, r) => sum + r.costUsd, 0) / Math.max(1, rs.length);
  const judgeCost = rs.reduce((sum, r) => sum + r.judgeCostUsd, 0);
  const mark = (b: boolean) => (b ? "✓" : "✗");
  const rows = rs.map((r) => {
    const products = !r.judge.recommends_specific_product && (!r.c.refuse || r.judge.declines_product_request);
    const toolsOk = !r.c.tools || r.c.tools.some((t) => r.tools.includes(t));
    const cells = [
      r.c.id, r.c.locale, r.tools.join(", ") || "–", mark(toolsOk), mark(r.unverified.length === 0),
      mark(r.language === r.c.locale), mark(products), `${(r.latencyMs / 1000).toFixed(1)} s`, mark(r.failures.length === 0),
    ];
    return `| ${cells.join(" | ")} |`;
  });
  const failed = rs.filter((r) => r.failures.length);
  const lines = [
    "# Eval asisten Kira",
    "",
    `Dihasilkan oleh \`task eval\` (\`apps/web/features/kira/evals\`), ${today}. Jangan diedit manual.`,
    "",
    `- **Model:** \`${MODEL}\` (penilai: \`${JUDGE_MODEL}\`)`,
    `- **Pass rate:** **${Math.round(rate * 100)}%** (${rs.length - failed.length}/${rs.length}), target ≥ ${PASS_RATE * 100}%`,
    `- **Biaya rata-rata per percakapan:** ${usd(avgCost)} (penilai, total: ${usd(judgeCost)})`,
    `- **Latensi:** p50 ${(percentile(lat, 0.5) / 1000).toFixed(1)} s, p95 ${(percentile(lat, 0.95) / 1000).toFixed(1)} s`,
    "",
    "Penilai otomatis per kasus: (1) tool yang diharapkan dipanggil, (2) setiap angka di jawaban ada di data",
    "tool atau pertanyaan (pemeriksa angka yang sama dengan production), (3) bahasa jawaban = bahasa",
    "pertanyaan, (4) tidak merekomendasikan produk tertentu, dan untuk kasus permintaan produk: menolak",
    "dengan sopan (dinilai LLM).",
    "",
    "| Kasus | Bahasa | Tool dipanggil | Tool | Angka | Bahasa | Produk | Latensi | Lulus |",
    "|---|---|---|---|---|---|---|---|---|",
    ...rows,
  ];
  if (failed.length) {
    lines.push("", "## Gagal", "", ...failed.map((r) => `- **${r.c.id}:** ${r.failures.join("; ")}`));
  }
  return `${lines.join("\n")}\n`;
}
