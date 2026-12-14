import { describe, expect, it } from "vitest";
import type { EngineInput } from "./types";
import { buildInputs, defaultSaving, monthsBetween, ratioZone, simulatorQuery } from "./scenarios";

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
