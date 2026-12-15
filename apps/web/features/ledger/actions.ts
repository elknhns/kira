"use server";

import type { NewAccount } from "@kira/api-client";
import { api } from "@/lib/api/server";

export type ActionResult = { ok: true } | { ok: false; code: string };

const UUID = /^[0-9a-f-]{36}$/i;

async function result(p: Promise<{ error?: unknown; response: Response }>): Promise<ActionResult> {
  try {
    const { error, response } = await p;
    if (response.ok) return { ok: true };
    return { ok: false, code: (error as { code?: string } | undefined)?.code ?? "UNKNOWN" };
  } catch {
    return { ok: false, code: "UNKNOWN" };
  }
}

/** Akun baru + saldo awal (jurnal pembuka di Go). Validasi isian ada di Go. */
export async function createAccount(body: NewAccount): Promise<ActionResult> {
  return result(api().POST("/v1/accounts", { body }));
}

export async function renameAccount(id: string, name: string): Promise<ActionResult> {
  if (!UUID.test(id)) return { ok: false, code: "INVALID_REQUEST" };
  return result(api().PATCH("/v1/accounts/{id}", { params: { path: { id } }, body: { name } }));
}

/** Hanya akun bersaldo nol (409 ACCOUNT_NOT_EMPTY selain itu): riwayatnya tetap utuh. */
export async function archiveAccount(id: string): Promise<ActionResult> {
  if (!UUID.test(id)) return { ok: false, code: "INVALID_REQUEST" };
  return result(api().POST("/v1/accounts/{id}/archive", { params: { path: { id } } }));
}
