"use server";

import type { Account, Category, EnvelopeMonth, NewTransaction } from "@kira/api-client";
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

/**
 * Catat transaksi. key dibuat browser sekali per form (crypto.randomUUID): kirim ulang setelah
 * jaringan putus atau klik ganda tetap menghasilkan satu jurnal.
 */
export async function recordTransaction(body: NewTransaction, key: string): Promise<ActionResult> {
  if (!/^[A-Za-z0-9-]{8,100}$/.test(key)) return { ok: false, code: "INVALID_REQUEST" };
  return result(api().POST("/v1/entries", { params: { header: { "Idempotency-Key": key } }, body }));
}

/** Koreksi = jurnal balik; aman diulang (Go memakai key per jurnal). */
export async function reverseEntry(id: string): Promise<ActionResult> {
  if (!UUID.test(id)) return { ok: false, code: "INVALID_REQUEST" };
  return result(api().POST("/v1/entries/{id}/reverse", { params: { path: { id } } }));
}

export async function createCategory(name: string, kind: "income" | "expense"): Promise<{ ok: true; id: string } | { ok: false; code: string }> {
  try {
    const { data, error } = await api().POST("/v1/categories", { body: { name, kind } });
    if (data) return { ok: true, id: data.id };
    return { ok: false, code: (error as { code?: string } | undefined)?.code ?? "UNKNOWN" };
  } catch {
    return { ok: false, code: "UNKNOWN" };
  }
}

export type TxnData = { accounts: Account[]; categories: Category[]; envelopes: EnvelopeMonth[] };

/** Data untuk form transaksi (dipanggil saat Tambah cepat dibuka, bukan di setiap halaman). */
export async function transactionData(): Promise<TxnData | null> {
  const [acc, cat, env] = await Promise.all([
    api().GET("/v1/accounts"),
    api().GET("/v1/categories"),
    api().GET("/v1/envelopes"),
  ]);
  if (!acc.data || !cat.data) return null;
  return { accounts: acc.data.accounts, categories: cat.data.categories, envelopes: env.data?.envelopes ?? [] };
}
