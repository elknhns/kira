"use server";

import type { OnboardingRequest } from "@kira/api-client";
import { api } from "@/lib/api/server";

export type OnboardingResult = { ok: true } | { ok: false; code: string };

/** Simpan seluruh wizard sekaligus. Go memvalidasi semuanya dan aman dipanggil ulang. */
export async function completeOnboarding(body: OnboardingRequest): Promise<OnboardingResult> {
  try {
    const { error, response } = await api().POST("/v1/onboarding", { body });
    if (!response.ok) return { ok: false, code: (error as { code?: string } | undefined)?.code ?? "UNKNOWN" };
    return { ok: true };
  } catch (e) {
    return { ok: false, code: (e as { code?: string }).code ?? "UNKNOWN" };
  }
}

