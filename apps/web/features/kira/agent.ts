import "server-only";
import { isStepCount, streamText, type ModelMessage, type StepResult } from "ai";
import { DIP_PRESET, KPR_PRESET, PARENTS_PRESET, RISK_VOLATILITY, WEDDING_PRESET } from "@/lib/engine/scenarios";
import { unverifiedNumbers, type CheckLocale } from "./numbers";
import { systemPrompt } from "./prompt";
import { kiraTools } from "./tools";

// Satu tempat konfigurasi model Kira: dipakai route chat dan runner eval, supaya eval menguji
// prompt, tool, dan batas yang sama persis dengan yang dilihat pengunjung.

export const MODEL = process.env.AI_MODEL ?? "anthropic/claude-haiku-5.5";
// Cadangan bila Gateway tidak mengirim biaya: harga per token model default (US$, cek /v1/models).
const PRICE = { in: Number(process.env.AI_PRICE_IN ?? 0.0000001), out: Number(process.env.AI_PRICE_OUT ?? 0.0000005) };

export function streamKira({ messages, locale, today, abortSignal, tags = [] }: {
  messages: ModelMessage[];
  locale: CheckLocale;
  today: string;
  abortSignal?: AbortSignal;
  tags?: string[];
}) {
  return streamText({
    model: MODEL,
    instructions: systemPrompt(locale, today),
    messages,
    tools: kiraTools,
    stopWhen: isStepCount(5),
    maxOutputTokens: 800,
    // Angka datang dari tool, bukan dari "berpikir" model; reasoning hanya memakan token keluaran
    // (pernah menghabiskan batas 800 sebelum teks jawaban sempat ditulis).
    reasoning: "none",
    abortSignal,
    providerOptions: { gateway: { tags: ["kira-chat", `locale:${locale}`, ...tags] } },
    onError: ({ error }) => console.error("kira: model gagal", error instanceof Error ? error.message : error),
  });
}

type Steps = StepResult<typeof kiraTools>[];

/** Summary tool (yang dilihat model) dari langkah-langkah giliran ini. */
export function toolSummaries(steps: Steps): unknown[] {
  return steps.flatMap((s) => s.toolResults.map((r) => (r.output as { summary?: unknown }).summary));
}

/**
 * Asumsi preset Kira yang tertulis di deskripsi tool dan tampil di simulator (bukan data user).
 * Model boleh menyebutnya tanpa memanggil tool, mis. saat menjelaskan skenario KPR.
 */
const PRESETS = {
  kpr: { price: KPR_PRESET.price, down_payment_pct: KPR_PRESET.down_payment * 100, costs_pct: KPR_PRESET.costs * 100, rate_pct: KPR_PRESET.annual_rate * 100, years: KPR_PRESET.years },
  dip: { drop_pct: DIP_PRESET.drop * 100 },
  wedding: { cost: WEDDING_PRESET.cost, monthly_extra: WEDDING_PRESET.monthlyExtra },
  parents: { monthly: PARENTS_PRESET.monthly },
  risk_pct: Object.values(RISK_VOLATILITY).map((v) => v * 100),
  ratio_zones_pct: [30, 35],
};

/** Angka di teks jawaban yang tidak ada di data tool, preset Kira, atau teks user (lihat numbers.ts). */
export function checkAnswer(steps: Steps, earlierToolData: unknown[], userText: string, locale: CheckLocale) {
  const text = steps.map((s) => s.text).join("\n");
  return { text, unverified: unverifiedNumbers(text, [PRESETS, ...earlierToolData, ...toolSummaries(steps)], userText, locale) };
}

/** Biaya giliran: dari metadata Gateway, atau dari harga per token bila tidak ada. */
export function costOf(steps: Steps, usage: { inputTokens?: number; outputTokens?: number }) {
  const gatewayCost = steps.reduce((sum, s) => sum + Number((s.providerMetadata?.gateway as { cost?: unknown } | undefined)?.cost ?? NaN), 0);
  const tokensIn = usage.inputTokens ?? 0;
  const tokensOut = usage.outputTokens ?? 0;
  const costUsd = Number.isFinite(gatewayCost) ? gatewayCost : tokensIn * PRICE.in + tokensOut * PRICE.out;
  return { tokensIn, tokensOut, costUsd };
}
