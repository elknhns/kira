import "server-only";
import { tool, type InferUITools } from "ai";
import { z } from "zod";
import type { Goal, SimulationBaseline } from "@kira/api-client";
import { api, unwrap } from "@/lib/api/server";
import { DIP_PRESET, KPR_PRESET, SCENARIOS, buildInputs, defaultSaving, simulatorQuery } from "@/lib/engine/scenarios";
import type { ProjectionResult } from "@/lib/engine/types";

// Tool asisten Kira (TD §8.2). Semuanya read-only, dan AI tidak pernah menghitung sendiri:
// setiap angka berasal dari Go API atau engine simulasi.
//
// Tiap tool mengembalikan { view, summary }:
//   - view: data lengkap untuk kartu di chat (grafik, tabel), tidak dikirim ke LLM;
//   - summary: ringkasan agregat yang dikirim ke LLM (toModelOutput), tanpa ID, nomor rekening,
//     atau deskripsi transaksi mentah (TD §14). Pemeriksa angka (numbers.ts) memakai summary.

const MONTH = z.string().regex(/^\d{4}-(0[1-9]|1[0-2])$/).describe("Bulan YYYY-MM; kosongkan untuk bulan terakhir yang lengkap");

/** Ambang zona rasio cicilan (sama dengan reports.Debts & ratioZone), ikut di summary agar LLM dan pemeriksa angka mengenalinya. */
const RATIO_ZONES_PCT = { safe_below: 30, danger_from: 35 } as const;

const toModel = <I,>({ output }: { input: I; output: { summary: unknown } }) => ({ type: "json" as const, value: (output?.summary ?? null) as never });

const goalSummary = (g: Goal) => ({ name: g.name, target: g.target, saved: g.saved, progress: g.progress, target_date: g.target_date ?? null, priority: g.priority });

export const kiraTools = {
  get_net_worth: tool({
    description: "Kekayaan bersih user sekarang: total aset, utang, dan dana likuid (IDR).",
    inputSchema: z.object({}),
    execute: async () => {
      const nw = await unwrap(api().GET("/v1/reports/net-worth", { params: { query: { months: 12 } } }));
      const summary = { as_of: nw.as_of, currency: nw.currency, assets: nw.assets, liabilities: nw.liabilities, net_worth: nw.net_worth, liquid: nw.liquid };
      return { view: { ...summary, points: nw.points.map((p) => ({ date: p.date, net_worth: p.net_worth })) }, summary };
    },
    toModelOutput: toModel,
  }),

  get_cashflow: tool({
    description: "Arus kas satu bulan: pemasukan, pengeluaran per kategori, dan yang tersisa/ditabung.",
    inputSchema: z.object({ month: MONTH.optional() }),
    execute: async ({ month }) => {
      const cf = await unwrap(api().GET("/v1/reports/cashflow", { params: { query: month ? { month } : {} } }));
      const label = new Map(cf.nodes.map((n) => [n.id, n]));
      const expenses = cf.links
        .filter((l) => label.get(l.target)?.kind === "expense")
        .map((l) => ({ category: label.get(l.target)?.label ?? "", amount: l.value }))
        .sort((a, b) => Number(b.amount) - Number(a.amount));
      const summary = { month: cf.month, currency: cf.currency, income: cf.income, expense: cf.expense, saved: cf.saved, saved_rate: cf.saved_rate ?? null, expenses };
      return { view: summary, summary };
    },
    toModelOutput: toModel,
  }),

  list_goals: tool({
    description: "Tujuan keuangan user (mis. dana darurat, DP rumah): target, terkumpul, progres, prioritas.",
    inputSchema: z.object({}),
    execute: async () => {
      const { goals } = await unwrap(api().GET("/v1/goals"));
      const summary = { goals: goals.map(goalSummary) };
      return { view: summary, summary };
    },
    toModelOutput: toModel,
  }),

  get_debts_and_limits: tool({
    description: "Utang, limit kartu/paylater, cicilan berjalan, dan rasio cicilan terhadap pemasukan (zona aman <30%, waspada 30–35%, bahaya ≥35%).",
    inputSchema: z.object({}),
    execute: async () => {
      const d = await unwrap(api().GET("/v1/debts"));
      const summary = {
        currency: d.currency, total_debt: d.total, monthly_installments: d.monthly_installments, monthly_income: d.monthly_income,
        installment_ratio: d.installment_ratio ?? null, zone: d.zone ?? null, headroom_to_30pct: d.headroom, ratio_zones_pct: RATIO_ZONES_PCT,
        accounts: d.accounts.map(({ account: a, installments }) => ({
          name: a.name, kind: a.subtype, balance: a.balance,
          limit: a.credit?.limit ?? null, available: a.credit?.available ?? null, utilization: a.credit?.utilization ?? null,
          installments: installments.map((i) => ({ description: i.description, monthly: i.monthly, months_left: i.months_left, remaining: i.remaining })),
        })),
      };
      return { view: summary, summary };
    },
    toModelOutput: toModel,
  }),

  get_budget_status: tool({
    description: "Status amplop anggaran satu bulan: dianggarkan, terpakai, sisa per amplop, dan uang yang belum dialokasikan.",
    inputSchema: z.object({ month: MONTH.optional() }),
    execute: async ({ month }) => {
      const v = await unwrap(api().GET("/v1/envelopes", { params: { query: month ? { month } : {} } }));
      const summary = {
        month: v.month, unassigned: v.unassigned, envelopes_total: v.envelopes_total,
        envelopes: v.envelopes.map((e) => ({ name: e.name, kind: e.kind, budgeted: e.budgeted, spent: e.activity, balance: e.balance, used: e.used ?? null })),
      };
      return { view: summary, summary };
    },
    toModelOutput: toModel,
  }),

  get_market_snapshot: tool({
    description: "Kurs USD/IDR terbaru (ECB) dan BI-Rate yang berlaku, dengan tanggal dan sumber.",
    inputSchema: z.object({}),
    execute: async () => {
      const m = await unwrap(api().GET("/v1/market"));
      const summary = {
        usd_idr: m.usd_idr ? { rate: m.usd_idr.rate, date: m.usd_idr.rate_date, source: m.usd_idr.source } : null,
        bi_rate: m.bi_rate ? { rate_pct: m.bi_rate.rate_pct, effective_date: m.bi_rate.effective_date } : null,
      };
      return { view: { ...summary, bi_rate_source: m.bi_rate?.source_url ?? null }, summary };
    },
    toModelOutput: toModel,
  }),

  run_projection: tool({
    description:
      "Simulasi dana likuid 10 tahun dari data user, dengan engine simulasi Kira. Tanpa parameter = kondisi sekarang. " +
      "Skenario: 'kpr' = beli rumah Rp 1,25 M dengan KPR (DP 20%, biaya 5%, bunga 9%/th, 20 th) begitu DP terkumpul; " +
      "'dip' = pasar turun 30% pada Maret 2029. Hasil menampilkan kapan tiap tujuan tercapai, dibandingkan baseline.",
    inputSchema: z.object({
      monthly_saving: z.number().int().min(0).max(200_000_000).optional().describe("Tabungan per bulan (IDR). Kosongkan untuk rata-rata 3 bulan terakhir."),
      annual_return_pct: z.number().min(0).max(12).optional().describe("Return tahunan dalam persen (0–12). Default 6."),
      inflation_pct: z.number().min(0).max(8).optional().describe("Inflasi tahunan dalam persen (0–8). Default 2,5 (sasaran BI)."),
      scenarios: z.array(z.enum(SCENARIOS)).max(2).default([]).describe("Skenario yang dibandingkan dengan baseline."),
    }),
    execute: async ({ monthly_saving, annual_return_pct, inflation_pct, scenarios }) => {
      const baseline: SimulationBaseline = await unwrap(api().GET("/v1/simulation/baseline"));
      const base = baseline.input;
      const params = {
        saving: monthly_saving ?? defaultSaving(base),
        annualReturn: annual_return_pct === undefined ? base.annual_return : annual_return_pct / 100,
        inflation: inflation_pct === undefined ? base.inflation : inflation_pct / 100,
        scenarios: [...new Set(scenarios)],
      };
      const results = (await Promise.all(
        buildInputs(base, params).map((input) => unwrap(api().POST("/v1/simulation/run", { body: input as never }))),
      )) as ProjectionResult[];
      const [baseResult, scenarioResult] = results;
      return {
        view: {
          baseline: baseResult, scenario: scenarioResult ?? null, params,
          goals: base.goals.map((g) => ({ id: g.id, name: g.name, target: g.target })),
          query: simulatorQuery(base, params),
        },
        summary: projectionSummary(base, params, baseResult, scenarioResult),
      };
    },
    toModelOutput: toModel,
  }),
};

export type KiraTools = InferUITools<typeof kiraTools>;

function projectionSummary(
  base: SimulationBaseline["input"],
  p: { saving: number; annualReturn: number; inflation: number; scenarios: string[] },
  baseResult: ProjectionResult,
  scenarioResult?: ProjectionResult,
) {
  const end = (r: ProjectionResult) => {
    const last = r.points[r.points.length - 1];
    return { month: last.month, liquid_nominal: Math.round(last.nominal), liquid_real: Math.round(last.real) };
  };
  const goals = base.goals.map((g, i) => ({
    name: g.name,
    target_today: Math.round(g.target),
    reached_baseline: baseResult.goals[i]?.month ?? null,
    ...(scenarioResult ? { reached_with_scenario: scenarioResult.goals[i]?.month ?? null } : {}),
  }));
  const main = scenarioResult ?? baseResult;
  return {
    assumptions: {
      start_month: base.start_month, horizon_months: base.horizon_months, starting_liquid: Math.round(base.liquid),
      monthly_saving: p.saving, annual_return_pct: Math.round(p.annualReturn * 1000) / 10, inflation_pct: Math.round(p.inflation * 1000) / 10,
      model: "Satu kantong dana likuid, return & inflasi tetap, dimajemukkan bulanan; cicilan lunas menjadi tabungan.",
    },
    scenarios: p.scenarios.map((s) =>
      s === "kpr"
        ? { id: "kpr", house_price: KPR_PRESET.price, down_payment_pct: KPR_PRESET.down_payment * 100, costs_pct: KPR_PRESET.costs * 100, rate_pct: KPR_PRESET.annual_rate * 100, years: KPR_PRESET.years }
        : { id: "dip", market_drop_pct: DIP_PRESET.drop * 100, month: DIP_PRESET.month },
    ),
    baseline_end: end(baseResult),
    ...(scenarioResult ? { scenario_end: end(scenarioResult) } : {}),
    goals,
    kpr: main.kpr
      ? { purchase_month: main.kpr.month, upfront: Math.round(main.kpr.upfront), loan: Math.round(main.kpr.loan), monthly_installment: Math.round(main.kpr.monthly), installment_ratio: Math.round(main.kpr.installment_ratio * 1000) / 1000, ratio_zones_pct: RATIO_ZONES_PCT }
      : null,
    first_shortfall: main.first_shortfall,
  };
}
