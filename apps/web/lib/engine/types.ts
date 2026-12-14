// Tipe engine simulasi. Input berasal dari OpenAPI (sama dengan engine.Input di Go);
// Result ditulis tangan mengikuti packages/engine/project.go (Result, GoalHit, KPRResult)
// dan dijaga test paritas: bentuk JSON-nya identik di Go native dan WASM.
// Angka di sini float (pengecualian aturan uang): hasil simulasi, bukan pembukuan.
import type { EngineInput } from "@kira/api-client";

export type { EngineInput };
export type Month = string; // "YYYY-MM"

export type KprEvent = {
  type: "kpr";
  month?: Month;
  price: number;
  down_payment: number;
  costs: number;
  annual_rate: number;
  years: number;
  reserve_goal?: string;
};

export type MarketDipEvent = { type: "market_dip"; month: Month; drop: number };

/** Uang masuk (+) / keluar (−) sekali pada `month`, nilai hari ini (ikut inflasi). */
export type LumpSumEvent = { type: "lump_sum"; month: Month; amount: number };

/** Tabungan per bulan berubah `amount` mulai `month` selama `months` bulan (0/kosong = sampai akhir). */
export type MonthlyChangeEvent = { type: "monthly_change"; month: Month; amount: number; months?: number };

export type EngineEvent = KprEvent | MarketDipEvent | LumpSumEvent | MonthlyChangeEvent;

export type ScenarioInput = Omit<EngineInput, "events"> & { events: EngineEvent[] };

export type ProjectionPoint = { month: Month; nominal: number; real: number };

export type GoalHit = { id: string; month: Month | null; target: number; on_track: boolean };

export type KprResult = {
  month: Month | null;
  price: number;
  upfront: number;
  loan: number;
  monthly: number;
  months_paid: number;
  installment_ratio: number;
};

export type ProjectionResult = {
  points: ProjectionPoint[];
  goals: GoalHit[];
  kpr?: KprResult;
  first_shortfall: Month | null;
};

/** Sama dengan engine.MCResult (packages/engine/montecarlo.go). */
export type MonteCarloBand = { month: Month; p10: number; p50: number; p90: number; real_p10: number; real_p50: number; real_p90: number };
export type MonteCarloChance = { probability: number; p50_month: Month | null };
export type MonteCarloResult = {
  paths: number;
  seed: number;
  volatility: number;
  bands: MonteCarloBand[];
  goals: (MonteCarloChance & { id: string })[];
  kpr?: MonteCarloChance;
  shortfall_probability: number;
};
export type MonteCarloOptions = { input: ScenarioInput; paths: number; seed: number; volatility: number };
