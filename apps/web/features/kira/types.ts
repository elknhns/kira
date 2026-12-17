import type { UIMessage } from "ai";
import type { KiraTools } from "./tools";

/** Pesan chat Kira: metadata = sisa kuota; data part "check" = hasil pemeriksa angka. */
export type KiraMetadata = { remaining?: number };
export type KiraData = { check: { unverified: string[] } };
export type KiraUIMessage = UIMessage<KiraMetadata, KiraData, KiraTools>;

/** Kode error yang dikirim /api/chat sebagai body teks; dipetakan ke pesan i18n di UI. */
export const CHAT_ERRORS = ["AI_DAILY_LIMIT", "AI_BUDGET_EXHAUSTED", "AI_MONTHLY_LIMIT", "AI_CONSENT_REQUIRED", "AI_BAD_REQUEST", "AI_UNAVAILABLE"] as const;
export type ChatError = (typeof CHAT_ERRORS)[number];

export const MAX_INPUT_CHARS = 500;
