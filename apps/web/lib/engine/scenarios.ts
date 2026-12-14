// Preset skenario & perakitan input engine dari baseline + parameter slider.
// Semua asumsi di sini ditampilkan di UI sebagai asumsi, bukan rekomendasi produk.
import type { EngineEvent, EngineInput, KprEvent, MarketDipEvent, MonteCarloOptions, ScenarioInput } from "./types";

export const SCENARIOS = ["kpr", "dip", "wedding", "parents"] as const;
export type ScenarioId = (typeof SCENARIOS)[number];

/** Rumah Rp 1,25 M (nilai hari ini): DP 20% = target DP rumah Raka, biaya akad dll. 5%. */
export const KPR_PRESET: Omit<KprEvent, "reserve_goal"> = {
  type: "kpr",
  price: 1_250_000_000,
  down_payment: 0.2,
  costs: 0.05,
  annual_rate: 0.09, // rata-rata kasar bunga promo + floating selama tenor; asumsi
  years: 20,
};

export const DIP_PRESET: MarketDipEvent = { type: "market_dip", month: "2029-03", drop: 0.3 };

/**
 * Menikah: biaya pernikahan sekali (= target tujuan "Nikah" Raka) 12 bulan dari sekarang, lalu
 * biaya rumah tangga bertambah tiap bulan. Nilai hari ini, ikut inflasi.
 */
export const WEDDING_PRESET = { monthsFromStart: 12, cost: 150_000_000, monthlyExtra: 2_000_000 };

/** Menanggung orang tua: kiriman bulanan mulai bulan depan sampai akhir horizon (nilai hari ini). */
export const PARENTS_PRESET = { monthsFromStart: 1, monthly: 2_500_000 };

/** Parameter yang bisa diubah AI dari preset (mis. "kalau aku nikah tahun depan"). */
export type ScenarioOverrides = { weddingMonth?: string; weddingCost?: number; parentsMonthly?: number };

/** Monte Carlo di simulator: 1.000 jalur, seed tetap (hasil bisa diulang dan sama dengan tool AI). */
export const MC_PATHS = 1000;
export const MC_SEED = 42;
/** Tingkat naik-turun pasar = simpangan baku return tahunan. */
export const RISKS = ["low", "mid", "high"] as const;
export type Risk = (typeof RISKS)[number];
export const RISK_VOLATILITY: Record<Risk, number> = { low: 0.05, mid: 0.1, high: 0.15 };

export function monteCarloOptions(input: ScenarioInput, risk: Risk): MonteCarloOptions {
  return { input, paths: MC_PATHS, seed: MC_SEED, volatility: RISK_VOLATILITY[risk] };
}

/** "YYYY-MM" + n bulan. */
export function addMonths(month: string, n: number): string {
  const [y, m] = month.split("-").map(Number);
  const total = y * 12 + (m - 1) + n;
  return `${Math.floor(total / 12)}-${String((total % 12) + 1).padStart(2, "0")}`;
}

/** Langkah slider tabungan; default tabungan dibulatkan ke langkah ini. */
export const SAVING_STEP = 50_000;

export function defaultSaving(base: EngineInput): number {
  return Math.round(base.monthly_saving / SAVING_STEP) * SAVING_STEP;
}

export type SimParams = {
  saving: number; // tabungan per bulan (IDR)
  annualReturn: number; // pecahan
  inflation: number; // pecahan
  scenarios: ScenarioId[];
};

export function scenarioEvents(ids: ScenarioId[], base: EngineInput, o: ScenarioOverrides = {}): EngineEvent[] {
  const events: EngineEvent[] = [];
  if (ids.includes("kpr")) {
    // Rumah dibeli begitu uang muka + biaya terkumpul tanpa mengganggu tujuan prioritas pertama
    // (dana darurat).
    events.push({ ...KPR_PRESET, reserve_goal: base.goals[0]?.id });
  }
  if (ids.includes("dip")) events.push(DIP_PRESET);
  if (ids.includes("wedding")) {
    const month = o.weddingMonth ?? addMonths(base.start_month, WEDDING_PRESET.monthsFromStart);
    events.push({ type: "lump_sum", month, amount: -(o.weddingCost ?? WEDDING_PRESET.cost) });
    events.push({ type: "monthly_change", month, amount: -WEDDING_PRESET.monthlyExtra });
  }
  if (ids.includes("parents")) {
    events.push({ type: "monthly_change", month: addMonths(base.start_month, PARENTS_PRESET.monthsFromStart), amount: -(o.parentsMonthly ?? PARENTS_PRESET.monthly) });
  }
  return events;
}

/** [baseline dengan slider, skenario] — skenario hanya ada bila ada yang dipilih. */
export function buildInputs(base: EngineInput, p: SimParams, o: ScenarioOverrides = {}): ScenarioInput[] {
  const withSliders: ScenarioInput = {
    ...base,
    monthly_saving: p.saving,
    annual_return: p.annualReturn,
    inflation: p.inflation,
    events: [],
  };
  if (p.scenarios.length === 0) return [withSliders];
  return [withSliders, { ...withSliders, events: scenarioEvents(p.scenarios, base, o) }];
}

/** Selisih bulan antara dua "YYYY-MM" (b − a). */
export function monthsBetween(a: string, b: string): number {
  const [ay, am] = a.split("-").map(Number);
  const [by, bm] = b.split("-").map(Number);
  return (by - ay) * 12 + (bm - am);
}

/** Zona rasio cicilan, ambang sama dengan API (reports.Debts): <30% aman, 30–35% waspada, ≥35% bahaya. */
export function ratioZone(ratio: number): "ok" | "warn" | "danger" {
  if (ratio >= 0.35) return "danger";
  if (ratio >= 0.3) return "warn";
  return "ok";
}

/**
 * Query string simulator untuk parameter ini (format nuqs di lib/engine/params: persen sebagai
 * angka persen, skenario dipisah koma). Nilai yang sama dengan default dihilangkan, seperti
 * clearOnDefault di simulator, supaya tautan "Buka di Simulator" pendek dan stabil.
 */
export function simulatorQuery(base: EngineInput, p: SimParams, o: ScenarioOverrides = {}, risk?: Risk): Record<string, string> {
  const q: Record<string, string> = {};
  if (p.scenarios.includes("wedding")) {
    if (o.weddingMonth && o.weddingMonth !== addMonths(base.start_month, WEDDING_PRESET.monthsFromStart)) q.wedding_month = o.weddingMonth;
    if (o.weddingCost !== undefined && o.weddingCost !== WEDDING_PRESET.cost) q.wedding_cost = String(o.weddingCost);
  }
  if (p.scenarios.includes("parents") && o.parentsMonthly !== undefined && o.parentsMonthly !== PARENTS_PRESET.monthly) {
    q.parents_monthly = String(o.parentsMonthly);
  }
  if (risk && risk !== "mid") q.risk = risk;
  if (p.saving !== defaultSaving(base)) q.saving = String(p.saving);
  const pct = (v: number) => String(Math.round(v * 10000) / 100);
  if (pct(p.annualReturn) !== pct(base.annual_return)) q.return = pct(p.annualReturn);
  if (pct(p.inflation) !== pct(base.inflation)) q.inflation = pct(p.inflation);
  if (p.scenarios.length) q.scenario = p.scenarios.join(",");
  return q;
}
