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
export type Goal = Schemas["Goal"];
export type SimulationBaseline = Schemas["SimulationBaseline"];
/** Input engine simulasi: angka float (pengecualian aturan uang), bukan nominal pembukuan. */
export type EngineInput = Schemas["EngineInput"];
/** Nominal desimal sebagai string. Jangan diubah ke number. */
export type Money = Schemas["Money"];
export type EnvelopeMonthView = Schemas["EnvelopeMonthView"];
export type EnvelopeMonth = Schemas["EnvelopeMonth"];
export type Rule = Schemas["Rule"];
export type RuleAction = Schemas["RuleAction"];
export type RuleRun = Schemas["RuleRun"];
export type RulePreview = Schemas["RulePreview"];
export type RuleInput = Schemas["RuleInput"];
export type RuleActionInput = Schemas["RuleActionInput"];
export type PendingIncome = Schemas["PendingIncome"];
export type Me = Schemas["Me"];
export type OnboardingRequest = Schemas["OnboardingRequest"];
export type OnboardingEnvelope = Schemas["OnboardingEnvelope"];
export type NewAccount = Schemas["NewAccount"];
export type NewTransaction = Schemas["NewTransaction"];
export type TransactionType = Schemas["TransactionType"];
export type Category = Schemas["Category"];
export type CsvMapping = Schemas["CsvMapping"];
export type ImportPreview = Schemas["ImportPreview"];
export type ImportRow = Schemas["ImportRow"];
export type ImportDecision = Schemas["ImportDecision"];
export type ImportResult = Schemas["ImportResult"];
export type RulePreviewLine = Schemas["RulePreviewLine"];
export type MarketSnapshot = Schemas["MarketSnapshot"];
export type NewsItem = Schemas["NewsItem"];

export function createKiraClient(baseUrl: string, init?: { fetch?: typeof fetch; headers?: HeadersInit }) {
  return createClient<paths>({ baseUrl, ...init });
}

export type KiraClient = ReturnType<typeof createKiraClient>;
