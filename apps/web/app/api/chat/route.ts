import {
  convertToModelMessages,
  createUIMessageStream,
  createUIMessageStreamResponse,
  safeValidateUIMessages,
  toUIMessageStream,
} from "ai";
import { MODEL, checkAnswer, costOf, streamKira } from "@/features/kira/agent";
import type { CheckLocale } from "@/features/kira/numbers";
import { recordUsage, takeQuota } from "@/features/kira/quota";
import { clientKey } from "@/lib/visitor";
import { kiraTools } from "@/features/kira/tools";
import { MAX_INPUT_CHARS, type ChatError, type KiraUIMessage } from "@/features/kira/types";

// Chat asisten Kira (TD §8.1): cek persetujuan & kuota → Claude lewat AI Gateway dengan tool
// read-only → stream jawaban + kartu → pemeriksa angka → catat token & biaya.
// Isi percakapan tidak disimpan di mana pun.

export const maxDuration = 60;

const HISTORY = 10; // pesan terakhir yang dikirim ke model: membatasi biaya per giliran

const fail = (code: ChatError, status: number) => new Response(code, { status, headers: { "content-type": "text/plain" } });

const textOf = (m: KiraUIMessage) => m.parts.map((p) => (p.type === "text" ? p.text : "")).join(" ");

export async function POST(req: Request) {
  const startedAt = performance.now();
  const body = (await req.json().catch(() => null)) as { messages?: unknown; locale?: unknown; consent?: unknown } | null;
  if (body?.consent !== true) return fail("AI_CONSENT_REQUIRED", 403);
  const locale: CheckLocale = body.locale === "en" ? "en" : "id";

  const parsed = await safeValidateUIMessages<KiraUIMessage>({ messages: body.messages, tools: kiraTools as never });
  if (!parsed.success) return fail("AI_BAD_REQUEST", 400);
  const messages = parsed.data.slice(-HISTORY);
  const last = messages[messages.length - 1];
  if (last?.role !== "user" || textOf(last).length > MAX_INPUT_CHARS || !textOf(last).trim()) return fail("AI_BAD_REQUEST", 400);

  const client = clientKey(req.headers);
  const quota = await takeQuota(client).catch(() => null);
  if (!quota) return fail("AI_UNAVAILABLE", 503);
  if ("refused" in quota) return fail(quota.refused, 429);

  const today = new Date().toISOString().slice(0, 10);
  const stream = createUIMessageStream<KiraUIMessage>({
    execute: async ({ writer }) => {
      const result = streamKira({ messages: await convertToModelMessages(messages, { tools: kiraTools }), locale, today, abortSignal: req.signal });
      writer.merge(
        toUIMessageStream({
          stream: result.stream,
          sendFinish: false,
          messageMetadata: ({ part }) => (part.type === "start" ? { remaining: quota.remaining } : undefined),
        }),
      );

      const steps = await result.steps;
      const earlier = messages.flatMap((m) => m.parts.flatMap((p) => ("output" in p && p.output ? [(p.output as { summary?: unknown }).summary] : [])));
      const userText = messages.filter((m) => m.role === "user").map(textOf).join("\n");
      const { unverified } = checkAnswer(steps, earlier, userText, locale);
      if (unverified.length) {
        console.warn(JSON.stringify({ msg: "kira: angka tidak terverifikasi", unverified, model: MODEL }));
        writer.write({ type: "data-check", data: { unverified } });
      }
      writer.write({ type: "finish" });

      const { tokensIn, tokensOut, costUsd } = costOf(steps, await result.totalUsage);
      await recordUsage(client, { tokensIn, tokensOut, costUsd, flagged: unverified.length > 0, latencyMs: performance.now() - startedAt }).catch((e) => console.error("kira: gagal mencatat pemakaian", e));
    },
    onError: (e) => {
      console.error("kira: chat gagal", e);
      return "AI_UNAVAILABLE";
    },
  });
  return createUIMessageStreamResponse({ stream });
}
