"use server";

import type { Account, Category, CsvMapping, EnvelopeMonth, ImportDecision, ImportPreview, ImportResult } from "@kira/api-client";
import { api } from "@/lib/api/server";

export type Result<T> = { ok: true; data: T } | { ok: false; code: string };

const UUID = /^[0-9a-f-]{36}$/i;
const MAX_CONTENT = 1 << 20;

async function call<T>(p: Promise<{ data?: T; error?: unknown }>): Promise<Result<T>> {
  try {
    const { data, error } = await p;
    if (data !== undefined) return { ok: true, data };
    return { ok: false, code: (error as { code?: string } | undefined)?.code ?? "UNKNOWN" };
  } catch {
    return { ok: false, code: "UNKNOWN" };
  }
}

export type ImportData = { accounts: Account[]; categories: Category[]; envelopes: EnvelopeMonth[] };

export async function importData(): Promise<ImportData | null> {
  const [acc, cat, env] = await Promise.all([api().GET("/v1/accounts"), api().GET("/v1/categories"), api().GET("/v1/envelopes")]);
  if (!acc.data || !cat.data) return null;
  return { accounts: acc.data.accounts, categories: cat.data.categories, envelopes: env.data?.envelopes ?? [] };
}

/** Pemetaan kolom terakhir untuk akun ini, atau null bila belum pernah impor. */
export async function savedMapping(account: string): Promise<CsvMapping | null> {
  if (!UUID.test(account)) return null;
  const res = await call(api().GET("/v1/imports/profiles/{account_id}", { params: { path: { account_id: account } } }));
  return res.ok ? (res.data.mapping ?? null) : null;
}

/** Baca file di Go (satu parser untuk CSV sekarang dan PDF nanti); tidak menulis apa pun. */
export async function previewImport(account: string, content: string, mapping: CsvMapping): Promise<Result<ImportPreview>> {
  if (!UUID.test(account) || content.length > MAX_CONTENT) return { ok: false, code: "INVALID_REQUEST" };
  return call(api().POST("/v1/imports/preview", { body: { account_id: account, content, mapping } }));
}

/** Catat maksimal 200 baris; aman diulang (key per baris). */
export async function commitImport(account: string, mapping: CsvMapping, rows: ImportDecision[]): Promise<Result<ImportResult>> {
  if (!UUID.test(account) || rows.length === 0 || rows.length > 200) return { ok: false, code: "INVALID_REQUEST" };
  return call(api().POST("/v1/imports/commit", { body: { account_id: account, mapping, rows } }));
}
