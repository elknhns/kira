"use server";

import { api } from "@/lib/api/server";
import { getSession } from "@/lib/auth/session";

export type DeleteResult = { ok: true } | { ok: false; code: string };

/**
 * Hapus akun beserta semua datanya (DELETE /v1/me). Sesi ikut terhapus di database, jadi
 * setelah ini request berikutnya otomatis kembali ke mode demo. Tanpa sesi: tidak ada yang dihapus.
 */
export async function deleteAccount(): Promise<DeleteResult> {
  if (!(await getSession())) return { ok: false, code: "UNAUTHENTICATED" };
  try {
    const { error, response } = await api().DELETE("/v1/me");
    if (response.ok) return { ok: true };
    return { ok: false, code: (error as { code?: string } | undefined)?.code ?? "UNKNOWN" };
  } catch {
    return { ok: false, code: "UNKNOWN" };
  }
}
