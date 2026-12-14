import "server-only";
import { createHash } from "node:crypto";

/**
 * Identitas pengunjung untuk batas harian (kuota AI, feedback): hash IP dengan garam rahasia.
 * IP mentah tidak pernah disimpan, dan tanpa garam hash IPv4 bisa ditebak ulang.
 */
export function clientKey(headers: Headers): string {
  const ip = headers.get("x-forwarded-for")?.split(",")[0]?.trim() || headers.get("x-real-ip") || "unknown";
  const salt = process.env.AI_CLIENT_SALT ?? "kira-local-dev";
  return createHash("sha256").update(`${salt}:${ip}`).digest("hex").slice(0, 32);
}
