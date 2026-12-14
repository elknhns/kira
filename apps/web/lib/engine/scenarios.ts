// Preset skenario & perakitan input engine dari baseline + parameter slider.
// Semua asumsi di sini ditampilkan di UI sebagai asumsi, bukan rekomendasi produk.
import type { EngineEvent, EngineInput, KprEvent, MarketDipEvent, ScenarioInput } from "./types";

export const SCENARIOS = ["kpr", "dip"] as const;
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

export function scenarioEvents(ids: ScenarioId[], base: EngineInput): EngineEvent[] {
  const events: EngineEvent[] = [];
  if (ids.includes("kpr")) {
    // Rumah dibeli begitu uang muka + biaya terkumpul tanpa mengganggu tujuan prioritas pertama
    // (dana darurat).
    events.push({ ...KPR_PRESET, reserve_goal: base.goals[0]?.id });
  }
  if (ids.includes("dip")) events.push(DIP_PRESET);
  return events;
}

/** [baseline dengan slider, skenario] — skenario hanya ada bila ada yang dipilih. */
export function buildInputs(base: EngineInput, p: SimParams): ScenarioInput[] {
  const withSliders: ScenarioInput = {
    ...base,
    monthly_saving: p.saving,
    annual_return: p.annualReturn,
    inflation: p.inflation,
    events: [],
  };
  if (p.scenarios.length === 0) return [withSliders];
  return [withSliders, { ...withSliders, events: scenarioEvents(p.scenarios, base) }];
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
export function simulatorQuery(base: EngineInput, p: SimParams): Record<string, string> {
  const q: Record<string, string> = {};
  if (p.saving !== defaultSaving(base)) q.saving = String(p.saving);
  const pct = (v: number) => String(Math.round(v * 10000) / 100);
  if (pct(p.annualReturn) !== pct(base.annual_return)) q.return = pct(p.annualReturn);
  if (pct(p.inflation) !== pct(base.inflation)) q.inflation = pct(p.inflation);
  if (p.scenarios.length) q.scenario = p.scenarios.join(",");
  return q;
}
