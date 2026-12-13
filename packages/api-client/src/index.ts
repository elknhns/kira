// Client bertipe untuk Kira API. Tipe di schema.gen.ts di-generate dari
// packages/api-spec/openapi.yaml (`pnpm --filter @kira/api-client gen`).
import createClient from "openapi-fetch";
import type { components, paths } from "./schema.gen";

export type Schemas = components["schemas"];
export type Account = Schemas["Account"];
export type NetWorth = Schemas["NetWorth"];
export type Problem = Schemas["Problem"];
/** Nominal desimal sebagai string. Jangan diubah ke number. */
export type Money = Schemas["Money"];

export function createKiraClient(baseUrl: string, init?: { fetch?: typeof fetch; headers?: HeadersInit }) {
  return createClient<paths>({ baseUrl, ...init });
}

export type KiraClient = ReturnType<typeof createKiraClient>;
