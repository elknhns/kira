import "server-only";
import { createHash } from "node:crypto";
import { ApiError, api, unwrap } from "@/lib/api/server";

// Kuota AI (TD §8.3). Pencatatannya di Go API (modul aiquota); di sini hanya identitas client
// dan pemanggilan. Client = hash IP pengunjung dengan garam rahasia: IP mentah tidak pernah
// disimpan, dan tanpa garam hash IPv4 bisa ditebak ulang.

export type QuotaRefusal = "AI_DAILY_LIMIT" | "AI_BUDGET_EXHAUSTED";

export function clientKey(headers: Headers): string {
  const ip = headers.get("x-forwarded-for")?.split(",")[0]?.trim() || headers.get("x-real-ip") || "unknown";
  const salt = process.env.AI_CLIENT_SALT ?? "kira-local-dev";
  return createHash("sha256").update(`${salt}:${ip}`).digest("hex").slice(0, 32);
}

/** Ambil jatah satu pesan. Mengembalikan sisa pesan hari ini, atau alasan penolakan. */
export async function takeQuota(client: string): Promise<{ remaining: number } | { refused: QuotaRefusal }> {
  try {
    const q = await unwrap(api().POST("/v1/ai/quota", { body: { client } }));
    return { remaining: q.remaining_today };
  } catch (e) {
    if (e instanceof ApiError && (e.code === "AI_DAILY_LIMIT" || e.code === "AI_BUDGET_EXHAUSTED")) return { refused: e.code };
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
