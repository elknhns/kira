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

export type EngineEvent = KprEvent | MarketDipEvent;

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
