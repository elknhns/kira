"use server";

import type { RulePreview } from "@kira/api-client";
import { api, unwrap } from "@/lib/api/server";

export type PreviewResult = { ok: true; preview: RulePreview } | { ok: false; code: string };

/**
 * Dry-run aturan gajian lewat API (browser tidak pernah memanggil API langsung).
 * Tidak menulis apa pun, jadi aman untuk akun demo yang hanya-baca.
 */
export async function previewRule(ruleId: string, income?: string): Promise<PreviewResult> {
  if (!/^[0-9a-f-]{36}$/i.test(ruleId) || (income !== undefined && !/^\d{1,13}$/.test(income))) {
    return { ok: false, code: "INVALID_REQUEST" };
  }
  try {
    const preview = await unwrap(
      api().POST("/v1/rules/{id}/preview", {
        params: { path: { id: ruleId } },
        body: income ? { income } : {},
      }),
    );
    return { ok: true, preview };
  } catch (e) {
    return { ok: false, code: (e as { code?: string }).code ?? "UNKNOWN" };
  }
}

export type ActionResult = { ok: true } | { ok: false; code: string };

const UUID = /^[0-9a-f-]{36}$/i;
const MONTH = /^\d{4}-\d{2}$/;
const AMOUNT = /^\d{1,13}$/;

async function result(p: Promise<{ error?: unknown; response: Response }>): Promise<ActionResult> {
  try {
    const { error, response } = await p;
    if (response.ok) return { ok: true };
    return { ok: false, code: (error as { code?: string } | undefined)?.code ?? "UNKNOWN" };
  } catch {
    return { ok: false, code: "UNKNOWN" };
  }
}

export async function createEnvelope(name: string, kind: "spending" | "goal"): Promise<ActionResult> {
  return result(api().POST("/v1/envelopes", { body: { name, kind } }));
}

export async function renameEnvelope(id: string, name: string): Promise<ActionResult> {
  if (!UUID.test(id)) return { ok: false, code: "INVALID_REQUEST" };
  return result(api().PATCH("/v1/envelopes/{id}", { params: { path: { id } }, body: { name } }));
}

/** Hanya amplop bersaldo nol yang tidak dipakai aturan gajian (409 selain itu). */
export async function archiveEnvelope(id: string): Promise<ActionResult> {
  if (!UUID.test(id)) return { ok: false, code: "INVALID_REQUEST" };
  return result(api().POST("/v1/envelopes/{id}/archive", { params: { path: { id } } }));
}

export async function reorderEnvelopes(ids: string[]): Promise<ActionResult> {
  if (ids.length === 0 || ids.length > 100 || !ids.every((id) => UUID.test(id))) return { ok: false, code: "INVALID_REQUEST" };
  return result(api().PUT("/v1/envelopes/order", { body: { ids } }));
}

/** amount = rupiah utuh sebagai string digit ("0" menghapus rencana bulan itu). */
export async function setEnvelopeBudget(id: string, month: string, amount: string): Promise<ActionResult> {
  if (!UUID.test(id) || !MONTH.test(month) || !AMOUNT.test(amount)) return { ok: false, code: "INVALID_REQUEST" };
  return result(api().PUT("/v1/envelopes/{id}/budget", { params: { path: { id } }, body: { month, amount } }));
}

/** key dibuat browser sekali per isian form, jadi kirim ulang tidak memindah dua kali. */
export async function moveFunds(from: string, to: string, amount: string, key: string): Promise<ActionResult> {
  if (!UUID.test(from) || !UUID.test(to) || !AMOUNT.test(amount) || !UUID.test(key)) return { ok: false, code: "INVALID_REQUEST" };
  return result(api().POST("/v1/envelopes/moves", {
    params: { header: { "Idempotency-Key": key } },
    body: { from_envelope_id: from, to_envelope_id: to, amount },
  }));
}
