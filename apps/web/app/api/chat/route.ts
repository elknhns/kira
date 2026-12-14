import {
  convertToModelMessages,
  createUIMessageStream,
  createUIMessageStreamResponse,
  isStepCount,
  safeValidateUIMessages,
  streamText,
  toUIMessageStream,
} from "ai";
import { unverifiedNumbers, type CheckLocale } from "@/features/kira/numbers";
import { systemPrompt } from "@/features/kira/prompt";
import { clientKey, recordUsage, takeQuota } from "@/features/kira/quota";
import { kiraTools } from "@/features/kira/tools";
import { MAX_INPUT_CHARS, type ChatError, type KiraUIMessage } from "@/features/kira/types";

// Chat asisten Kira (TD §8.1): cek persetujuan & kuota → Claude lewat AI Gateway dengan tool
// read-only → stream jawaban + kartu → pemeriksa angka → catat token & biaya.
// Isi percakapan tidak disimpan di mana pun.

export const maxDuration = 60;

const MODEL = process.env.AI_MODEL ?? "anthropic/claude-haiku-5.5";
// Cadangan bila Gateway tidak mengirim biaya: harga per token model default (US$, cek /v1/models).
const PRICE = { in: Number(process.env.AI_PRICE_IN ?? 0.0000001), out: Number(process.env.AI_PRICE_OUT ?? 0.0000005) };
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
      const result = streamText({
        model: MODEL,
        instructions: systemPrompt(locale, today),
        messages: await convertToModelMessages(messages, { tools: kiraTools }),
        tools: kiraTools,
        stopWhen: isStepCount(5),
        maxOutputTokens: 800,
        // Angka datang dari tool, bukan dari "berpikir" model; reasoning hanya memakan token keluaran
        // (pernah menghabiskan batas 800 sebelum teks jawaban sempat ditulis).
        reasoning: "none",
        abortSignal: req.signal,
        providerOptions: { gateway: { tags: ["kira-chat", `locale:${locale}`] } },
        onError: ({ error }) => console.error("kira: model gagal", error instanceof Error ? error.message : error),
      });
      writer.merge(
        toUIMessageStream({
          stream: result.stream,
          sendFinish: false,
          messageMetadata: ({ part }) => (part.type === "start" ? { remaining: quota.remaining } : undefined),
        }),
      );

      const steps = await result.steps;
      const text = steps.map((s) => s.text).join("\n");
      const toolData = [
        ...messages.flatMap((m) => m.parts.flatMap((p) => ("output" in p && p.output ? [(p.output as { summary?: unknown }).summary] : []))),
        ...steps.flatMap((s) => s.toolResults.map((r) => (r.output as { summary?: unknown }).summary)),
      ];
      const userText = messages.filter((m) => m.role === "user").map(textOf).join("\n");
      const unverified = unverifiedNumbers(text, toolData, userText, locale);
      if (unverified.length) {
        console.warn(JSON.stringify({ msg: "kira: angka tidak terverifikasi", unverified, model: MODEL }));
        writer.write({ type: "data-check", data: { unverified } });
      }
      writer.write({ type: "finish" });

      const usage = await result.totalUsage;
      const gatewayCost = steps.reduce((sum, s) => sum + Number((s.providerMetadata?.gateway as { cost?: unknown } | undefined)?.cost ?? NaN), 0);
      const tokensIn = usage.inputTokens ?? 0;
      const tokensOut = usage.outputTokens ?? 0;
      const costUsd = Number.isFinite(gatewayCost) ? gatewayCost : tokensIn * PRICE.in + tokensOut * PRICE.out;
      await recordUsage(client, { tokensIn, tokensOut, costUsd, flagged: unverified.length > 0, latencyMs: performance.now() - startedAt }).catch((e) => console.error("kira: gagal mencatat pemakaian", e));
    },
    onError: (e) => {
      console.error("kira: chat gagal", e);
      return "AI_UNAVAILABLE";
    },
  });
  return createUIMessageStreamResponse({ stream });
}
