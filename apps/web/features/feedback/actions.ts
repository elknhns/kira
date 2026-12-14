"use server";

import { headers } from "next/headers";
import { api } from "@/lib/api/server";
import { clientKey } from "@/lib/visitor";

export type FeedbackResult = "sent" | "limit" | "invalid" | "failed";

export type FeedbackInput = { page: string; locale: "id" | "en"; sentiment: -1 | 0 | 1; message: string };

/** Kirim feedback ke Go API (modul feedback). Hanya halaman, bahasa, penilaian, dan pesan. */
export async function sendFeedback(input: FeedbackInput): Promise<FeedbackResult> {
  // Query string bisa berisi angka simulasi pengunjung: yang disimpan hanya path-nya.
  const page = input.page.split(/[?#]/)[0].slice(0, 200) || "/";
  try {
    const { response, error } = await api().POST("/v1/feedback", {
      body: { client: clientKey(await headers()), page, locale: input.locale, sentiment: input.sentiment, message: input.message },
    });
    if (response.ok) return "sent";
    const code = (error as { code?: string } | undefined)?.code;
    if (code === "FEEDBACK_DAILY_LIMIT") return "limit";
    if (code === "INVALID_REQUEST") return "invalid";
    console.error("kira: feedback ditolak", response.status, code);
  } catch (e) {
    console.error("kira: feedback gagal", e);
  }
  return "failed";
}
