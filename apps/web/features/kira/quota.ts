import "server-only";
import { ApiError, api, unwrap } from "@/lib/api/server";

// Kuota AI (TD §8.3). Pencatatannya di Go API (modul aiquota); di sini hanya pemanggilan.
// Identitas client: lib/visitor.ts.

export type QuotaRefusal = "AI_DAILY_LIMIT" | "AI_BUDGET_EXHAUSTED" | "AI_MONTHLY_LIMIT";

const REFUSALS = new Set<string>(["AI_DAILY_LIMIT", "AI_BUDGET_EXHAUSTED", "AI_MONTHLY_LIMIT"]);

/** Ambil jatah satu pesan. Mengembalikan sisa pesan hari ini, atau alasan penolakan. */
export async function takeQuota(client: string): Promise<{ remaining: number } | { refused: QuotaRefusal }> {
  try {
    const q = await unwrap(api().POST("/v1/ai/quota", { body: { client } }));
    return { remaining: q.remaining_today };
  } catch (e) {
    if (e instanceof ApiError && REFUSALS.has(e.code)) return { refused: e.code as QuotaRefusal };
    throw e;
  }
}

/** Catat satu jawaban selesai: token, biaya, flag pemeriksa angka, dan latensi (TD §15). */
export async function recordUsage(
  client: string,
  usage: { tokensIn: number; tokensOut: number; costUsd: number; flagged: boolean; latencyMs: number },
): Promise<void> {
  const { response } = await api().POST("/v1/ai/usage", {
    body: {
      client,
      tokens_in: usage.tokensIn,
      tokens_out: usage.tokensOut,
      cost_usd: usage.costUsd.toFixed(6),
      flagged: usage.flagged,
      latency_ms: Math.min(Math.round(usage.latencyMs), 600_000),
    },
  });
  if (!response.ok) throw new ApiError("USAGE_NOT_RECORDED", response.status);
}
