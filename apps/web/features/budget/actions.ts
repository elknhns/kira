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
