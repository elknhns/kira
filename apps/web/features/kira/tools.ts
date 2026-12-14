import "server-only";
import { tool, type InferUITools } from "ai";
import { z } from "zod";
import type { Goal, SimulationBaseline } from "@kira/api-client";
import { api, unwrap } from "@/lib/api/server";
import {
  DIP_PRESET, KPR_PRESET, PARENTS_PRESET, RISKS, SCENARIOS, WEDDING_PRESET, addMonths, buildInputs, defaultSaving, monteCarloOptions, monthsBetween,
  simulatorQuery, type ScenarioId, type ScenarioOverrides,
} from "@/lib/engine/scenarios";
import type { MonteCarloResult, ProjectionResult } from "@/lib/engine/types";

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

const SCENARIO_HELP =
  "'kpr' = beli rumah Rp 1,25 M dengan KPR (DP 20%, biaya 5%, bunga 9%/th, 20 th) begitu DP terkumpul; " +
  "'dip' = pasar turun 30% pada Maret 2029; " +
  "'wedding' = menikah: biaya pernikahan Rp 150 jt (ubah dengan wedding_cost) 12 bulan lagi (ubah dengan wedding_month), lalu biaya rumah tangga +Rp 2 jt/bln; " +
  "'parents' = menanggung orang tua Rp 2,5 jt/bln mulai bulan depan (ubah dengan parents_monthly).";

const SIM_INPUT = z.object({
  monthly_saving: z.number().int().min(0).max(200_000_000).optional().describe("Tabungan per bulan (IDR). Kosongkan untuk rata-rata 3 bulan terakhir."),
  annual_return_pct: z.number().min(0).max(12).optional().describe("Return tahunan dalam persen (0–12). Default 6."),
  inflation_pct: z.number().min(0).max(8).optional().describe("Inflasi tahunan dalam persen (0–8). Default 2,5 (sasaran BI)."),
  scenarios: z.array(z.enum(SCENARIOS)).max(4).default([]).describe("Skenario yang digabung dan dibandingkan dengan baseline."),
  wedding_month: z.string().regex(/^\d{4}-(0[1-9]|1[0-2])$/).optional().describe("Bulan menikah YYYY-MM (skenario wedding)."),
  wedding_cost: z.number().int().min(0).max(5_000_000_000).optional().describe("Biaya pernikahan, nilai hari ini (IDR)."),
  parents_monthly: z.number().int().min(0).max(100_000_000).optional().describe("Kiriman ke orang tua per bulan, nilai hari ini (IDR)."),
});

/** Persen dari pecahan (string atau angka), dibulatkan 1 desimal: "0.1766" → 17.7. */
const pct = (fraction: string | number) => Math.round(Number(fraction) * 1000) / 10;

/** Baseline user + parameter tool → input engine (preset yang sama dengan simulator). */
async function prepare(args: z.infer<typeof SIM_INPUT>) {
  const baseline: SimulationBaseline = await unwrap(api().GET("/v1/simulation/baseline"));
  const base = baseline.input;
  const params = {
    saving: args.monthly_saving ?? defaultSaving(base),
    annualReturn: args.annual_return_pct === undefined ? base.annual_return : args.annual_return_pct / 100,
    inflation: args.inflation_pct === undefined ? base.inflation : args.inflation_pct / 100,
    scenarios: [...new Set(args.scenarios)],
  };
  const overrides: ScenarioOverrides = { weddingMonth: args.wedding_month, weddingCost: args.wedding_cost, parentsMonthly: args.parents_monthly };
  return { base, params, overrides, inputs: buildInputs(base, params, overrides) };
}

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

  get_financial_health: tool({
    description:
      "Cek kesehatan keuangan: dana darurat (bulan pengeluaran+cicilan yang tertutup dana likuid), rasio cicilan, " +
      "rasio tabungan, dan pemakaian limit kartu/paylater, masing-masing dengan zona ok/warn/danger dan ambangnya.",
    inputSchema: z.object({}),
    execute: async () => {
      const h = await unwrap(api().GET("/v1/reports/health"));
      const summary = {
        as_of: h.as_of,
        checks: h.checks.map((c) => ({
          id: c.id, zone: c.zone ?? null, unit: c.unit,
          value: c.value === null ? null : c.unit === "ratio" ? pct(c.value) : Number(c.value).toFixed(1),
          ...(c.unit === "ratio" ? { value_unit: "percent" } : { value_unit: "months" }),
          numerator: c.numerator, denominator: c.denominator,
          ok_threshold: c.unit === "ratio" ? pct(c.ok_threshold) : c.ok_threshold,
          warn_threshold: c.unit === "ratio" ? pct(c.warn_threshold) : c.warn_threshold,
          higher_is_better: c.higher_is_better,
        })),
      };
      return { view: h, summary };
    },
    toModelOutput: toModel,
  }),

  run_projection: tool({
    description:
      "Simulasi dana likuid 10 tahun dari data user, dengan engine simulasi Kira. Tanpa parameter = kondisi sekarang. " +
      `Skenario: ${SCENARIO_HELP} Hasil menampilkan kapan tiap tujuan tercapai, dibandingkan baseline.`,
    inputSchema: SIM_INPUT,
    execute: async (args) => {
      const { base, params, overrides, inputs } = await prepare(args);
      const results = (await Promise.all(
        inputs.map((input) => unwrap(api().POST("/v1/simulation/run", { body: input as never }))),
      )) as ProjectionResult[];
      const [baseResult, scenarioResult] = results;
      return {
        view: {
          baseline: baseResult, scenario: scenarioResult ?? null, params, overrides,
          goals: base.goals.map((g) => ({ id: g.id, name: g.name, target: g.target })),
          query: simulatorQuery(base, params, overrides),
        },
        summary: projectionSummary(base, params, overrides, baseResult, scenarioResult),
      };
    },
    toModelOutput: toModel,
  }),

  run_monte_carlo: tool({
    description:
      "Monte Carlo: skenario yang sama dijalankan di 1.000 jalur pasar acak (return rata-rata sama, naik-turun sesuai risk). " +
      "Memberi PELUANG tiap tujuan tercapai tepat waktu, peluang rumah terbeli (skenario kpr), peluang dana minus, dan " +
      "rentang dana likuid (10%/median/90%). Pakai untuk pertanyaan 'seberapa yakin', 'peluang', 'kalau pasar jelek'. " +
      `Skenario sama dengan run_projection: ${SCENARIO_HELP}`,
    inputSchema: SIM_INPUT.extend({
      risk: z.enum(RISKS).default("mid").describe("Naik-turun pasar: low ±5%, mid ±10%, high ±15% per tahun."),
    }),
    execute: async ({ risk, ...args }) => {
      const { base, params, overrides, inputs } = await prepare(args);
      const input = inputs[inputs.length - 1];
      const mc = (await unwrap(api().POST("/v1/simulation/monte-carlo", { body: monteCarloOptions(input, risk) as never }))) as MonteCarloResult;
      const end = mc.bands[mc.bands.length - 1];
      return {
        view: {
          result: mc, params, overrides, risk,
          goals: base.goals.map((g) => ({ id: g.id, name: g.name, target: g.target, target_date: g.target_month ?? null })),
          query: simulatorQuery(base, params, overrides, risk),
        },
        summary: {
          assumptions: { ...assumptions(base, params), scenarios: scenarioSummary(base, params.scenarios, overrides) },
          paths: mc.paths, market_swing_pct_per_year: Math.round(mc.volatility * 100),
          liquid_at_end: { month: end.month, worst_10pct: end.p10, median: end.p50, best_10pct: end.p90 },
          goals: base.goals.map((g, i) => ({
            name: g.name, target_today: Math.round(g.target), target_month: g.target_month ?? null,
            chance_on_time_pct: pct(mc.goals[i]?.probability ?? 0), median_month: mc.goals[i]?.p50_month ?? null,
          })),
          kpr: mc.kpr ? { chance_bought_pct: pct(mc.kpr.probability), median_month: mc.kpr.p50_month } : null,
          chance_liquid_negative_pct: pct(mc.shortfall_probability),
        },
      };
    },
    toModelOutput: toModel,
  }),
};

export type KiraTools = InferUITools<typeof kiraTools>;

type Params = { saving: number; annualReturn: number; inflation: number; scenarios: ScenarioId[] };
type Base = SimulationBaseline["input"];

function assumptions(base: Base, p: Params) {
  return {
    start_month: base.start_month, horizon_months: base.horizon_months, starting_liquid: Math.round(base.liquid),
    monthly_saving: p.saving, annual_return_pct: Math.round(p.annualReturn * 1000) / 10, inflation_pct: Math.round(p.inflation * 1000) / 10,
    model: "Satu kantong dana likuid, return & inflasi tetap, dimajemukkan bulanan; cicilan lunas menjadi tabungan.",
  };
}

/** Parameter tiap skenario yang dipakai (preset atau pengganti dari AI), untuk dijelaskan ke user. */
function scenarioSummary(base: Base, ids: ScenarioId[], o: ScenarioOverrides) {
  return ids.map((s) => {
    switch (s) {
      case "kpr":
        return { id: s, house_price: KPR_PRESET.price, down_payment_pct: KPR_PRESET.down_payment * 100, costs_pct: KPR_PRESET.costs * 100, rate_pct: KPR_PRESET.annual_rate * 100, years: KPR_PRESET.years };
      case "dip":
        return { id: s, market_drop_pct: DIP_PRESET.drop * 100, month: DIP_PRESET.month };
      case "wedding":
        return {
          id: s, month: o.weddingMonth ?? addMonths(base.start_month, WEDDING_PRESET.monthsFromStart),
          wedding_cost_today: o.weddingCost ?? WEDDING_PRESET.cost, extra_household_cost_per_month_today: WEDDING_PRESET.monthlyExtra,
        };
      case "parents":
        return { id: s, from_month: addMonths(base.start_month, PARENTS_PRESET.monthsFromStart), per_month_today: o.parentsMonthly ?? PARENTS_PRESET.monthly };
    }
  });
}

/** Selisih bulan skenario vs baseline (positif = lebih lambat), supaya model tidak menghitung tanggal sendiri. */
function delay(base?: string | null, scenario?: string | null) {
  if (!base || !scenario) return {};
  const months = monthsBetween(base, scenario);
  return { delay_vs_baseline: { months, years: Math.floor(Math.abs(months) / 12), remaining_months: Math.abs(months) % 12 } };
}

function projectionSummary(base: Base, p: Params, o: ScenarioOverrides, baseResult: ProjectionResult, scenarioResult?: ProjectionResult) {
  const end = (r: ProjectionResult) => {
    const last = r.points[r.points.length - 1];
    return { month: last.month, liquid_nominal: Math.round(last.nominal), liquid_real: Math.round(last.real) };
  };
  const goals = base.goals.map((g, i) => ({
    name: g.name,
    target_today: Math.round(g.target),
    target_month: g.target_month ?? null,
    reached_baseline: baseResult.goals[i]?.month ?? null,
    ...(scenarioResult ? { reached_with_scenario: scenarioResult.goals[i]?.month ?? null, ...delay(baseResult.goals[i]?.month, scenarioResult.goals[i]?.month) } : {}),
  }));
  const main = scenarioResult ?? baseResult;
  return {
    assumptions: assumptions(base, p),
    scenarios: scenarioSummary(base, p.scenarios, o),
    baseline_end: end(baseResult),
    ...(scenarioResult ? { scenario_end: end(scenarioResult) } : {}),
    goals,
    kpr: main.kpr
      ? { purchase_month: main.kpr.month, upfront: Math.round(main.kpr.upfront), loan: Math.round(main.kpr.loan), monthly_installment: Math.round(main.kpr.monthly), installment_ratio: Math.round(main.kpr.installment_ratio * 1000) / 1000, ratio_zones_pct: RATIO_ZONES_PCT }
      : null,
    first_shortfall: main.first_shortfall,
  };
}
