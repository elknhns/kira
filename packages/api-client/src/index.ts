// Client bertipe untuk Kira API. Tipe di schema.gen.ts di-generate dari
// packages/api-spec/openapi.yaml (`pnpm --filter @kira/api-client gen`).
import createClient from "openapi-fetch";
import type { components, paths } from "./schema.gen";

export type Schemas = components["schemas"];
export type Account = Schemas["Account"];
export type NetWorth = Schemas["NetWorth"];
export type Problem = Schemas["Problem"];
export type NetWorthPoint = Schemas["NetWorthPoint"];
export type AccountDetail = Schemas["AccountDetail"];
export type Installment = Schemas["Installment"];
export type Entry = Schemas["Entry"];
export type EntryPage = Schemas["EntryPage"];
export type Debts = Schemas["Debts"];
export type DebtAccount = Schemas["DebtAccount"];
export type Cashflow = Schemas["Cashflow"];
/** Nominal desimal sebagai string. Jangan diubah ke number. */
export type Money = Schemas["Money"];

export function createKiraClient(baseUrl: string, init?: { fetch?: typeof fetch; headers?: HeadersInit }) {
  return createClient<paths>({ baseUrl, ...init });
}

export type KiraClient = ReturnType<typeof createKiraClient>;
