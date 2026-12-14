import { describe, expect, it } from "vitest";
import type { EngineInput } from "./types";
import { addMonths, buildInputs, defaultSaving, monthsBetween, ratioZone, simulatorQuery } from "./scenarios";

const base: EngineInput = {
  start_month: "2026-12",
  horizon_months: 120,
  liquid: 142_300_000,
  monthly_saving: 6_285_678,
  monthly_income: 18_345_678,
  annual_return: 0.06,
  inflation: 0.025,
  installments: [],
  goals: [{ id: "emergency", name: "Dana darurat", target: 60_000_000, inflation_linked: true }],
  events: [],
};

describe("buildInputs", () => {
  it("returns only the baseline when no scenario is picked, with slider values applied", () => {
    const inputs = buildInputs(base, { saving: 5_000_000, annualReturn: 0.08, inflation: 0.03, scenarios: [] });
    expect(inputs).toHaveLength(1);
    expect(inputs[0]).toMatchObject({ monthly_saving: 5_000_000, annual_return: 0.08, inflation: 0.03, events: [] });
  });

  it("adds a scenario that shares the sliders and reserves the first goal for KPR", () => {
    const [b, s] = buildInputs(base, { saving: 5_000_000, annualReturn: 0.06, inflation: 0.025, scenarios: ["kpr", "dip"] });
    expect(b.events).toEqual([]);
    expect(s.monthly_saving).toBe(5_000_000);
    expect(s.events.map((e) => e.type)).toEqual(["kpr", "market_dip"]);
    expect(s.events[0]).toMatchObject({ reserve_goal: "emergency" });
  });
});

describe("helpers", () => {
  it("counts months between YYYY-MM strings", () => {
    expect(monthsBetween("2028-07", "2029-01")).toBe(6);
    expect(monthsBetween("2029-01", "2028-07")).toBe(-6);
  });

  it("uses the same ratio zones as the API", () => {
    expect([ratioZone(0.2999), ratioZone(0.3), ratioZone(0.35)]).toEqual(["ok", "warn", "danger"]);
  });
});

describe("simulatorQuery", () => {
  const defaults = { saving: defaultSaving(base), annualReturn: base.annual_return, inflation: base.inflation, scenarios: [] };

  it("is empty for the simulator defaults", () => {
    expect(defaultSaving(base)).toBe(6_300_000);
    expect(simulatorQuery(base, defaults)).toEqual({});
  });

  it("writes only changed params, percents as percent numbers", () => {
    expect(simulatorQuery(base, { ...defaults, saving: 8_000_000, annualReturn: 0.075, scenarios: ["kpr", "dip"] }))
      .toEqual({ saving: "8000000", return: "7.5", scenario: "kpr,dip" });
  });
});

describe("life scenarios", () => {
  it("adds marriage a year out by default: one-off cost plus higher monthly costs", () => {
    const [, s] = buildInputs(base, { saving: 5_000_000, annualReturn: 0.06, inflation: 0.025, scenarios: ["wedding"] });
    expect(s.events).toEqual([
      { type: "lump_sum", month: "2027-12", amount: -150_000_000 },
      { type: "monthly_change", month: "2027-12", amount: -2_000_000 },
    ]);
  });

  it("lets the AI move the wedding and change the parents' allowance", () => {
    const [, s] = buildInputs(base, { saving: 5_000_000, annualReturn: 0.06, inflation: 0.025, scenarios: ["wedding", "parents"] },
      { weddingMonth: "2028-06", weddingCost: 100_000_000, parentsMonthly: 3_000_000 });
    expect(s.events).toEqual([
      { type: "lump_sum", month: "2028-06", amount: -100_000_000 },
      { type: "monthly_change", month: "2028-06", amount: -2_000_000 },
      { type: "monthly_change", month: "2027-01", amount: -3_000_000 },
    ]);
  });

  it("adds months across year boundaries", () => {
    expect(addMonths("2026-12", 1)).toBe("2027-01");
    expect(addMonths("2026-01", 23)).toBe("2027-12");
    expect(addMonths("2026-03", -3)).toBe("2025-12");
  });
});

describe("simulatorQuery overrides", () => {
  const p = { saving: defaultSaving(base), annualReturn: 0.06, inflation: 0.025, scenarios: ["wedding", "parents"] as ("wedding" | "parents")[] };
  it("only writes overrides that differ from the presets", () => {
    expect(simulatorQuery(base, p, { weddingMonth: "2027-12", weddingCost: 150_000_000, parentsMonthly: 2_500_000 })).toEqual({ scenario: "wedding,parents" });
    expect(simulatorQuery(base, p, { weddingMonth: "2028-06", parentsMonthly: 3_000_000 }, "high")).toEqual({
      scenario: "wedding,parents", wedding_month: "2028-06", parents_monthly: "3000000", risk: "high",
    });
  });
});
