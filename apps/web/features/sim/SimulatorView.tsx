"use client";

import { useMemo, useState } from "react";
import { useTranslations } from "next-intl";
import type { SimulationBaseline } from "@kira/api-client";
import { FanChart } from "@/components/charts/FanChart";
import { ProjectionChart, type ProjectionMarker, type ProjectionSeries } from "@/components/charts/ProjectionChart";
import { Card } from "@/components/ui/Card";
import { DataTable } from "@/components/ui/DataTable";
import { Meter } from "@/components/ui/Meter";
import { Slider } from "@/components/ui/Slider";
import { useSimParams, type View } from "@/lib/engine/params";
import {
  DIP_PRESET, KPR_PRESET, MC_PATHS, PARENTS_PRESET, RISKS, RISK_VOLATILITY, SAVING_STEP, WEDDING_PRESET, addMonths, buildInputs,
  defaultSaving as defaultSavingOf, monteCarloOptions, monthsBetween, ratioZone, type Risk, type ScenarioId,
} from "@/lib/engine/scenarios";
import type { ProjectionResult, ScenarioInput } from "@/lib/engine/types";
import { useMonteCarlo, useProjection } from "@/lib/engine/useProjection";
import { formatDate, formatMonthLong } from "@/lib/format/date";
import { formatMoney, formatMoneyCompact, formatPercent, type AppLocale } from "@/lib/money";

/** Nominal hasil simulasi (float) ditampilkan sebagai rupiah utuh. */
function useMoney(locale: AppLocale) {
  return {
    full: (v: number) => formatMoney(String(Math.round(v)), "IDR", locale),
    compact: (v: number, digits = 1) => formatMoneyCompact(Math.round(v), locale, "IDR", digits),
    pct: (fraction: number, digits = 1) => formatPercent(String(fraction), locale, digits),
    month: (m: string) => formatDate(`${m}-01`, locale, { month: "short", year: "numeric" }),
  };
}

export function SimulatorView({ baseline, locale }: { baseline: SimulationBaseline; locale: AppLocale }) {
  const t = useTranslations("Simulate");
  const fmt = useMoney(locale);
  const [params, setParams] = useSimParams();
  const base = baseline.input;

  const defaultSaving = defaultSavingOf(base);
  const saving = params.saving ?? defaultSaving;
  const annualReturn = (params.return ?? base.annual_return * 100) / 100;
  const inflation = (params.inflation ?? base.inflation * 100) / 100;
  const scenarios = params.scenario;
  const view = params.view;

  const { wedding_month: weddingMonth, wedding_cost: weddingCost, parents_monthly: parentsMonthly } = params;
  const overrides = useMemo(
    () => ({ weddingMonth: weddingMonth ?? undefined, weddingCost: weddingCost ?? undefined, parentsMonthly: parentsMonthly ?? undefined }),
    [weddingMonth, weddingCost, parentsMonthly],
  );
  const inputs = useMemo(
    () => buildInputs(base, { saving, annualReturn, inflation, scenarios }, overrides),
    [base, saving, annualReturn, inflation, scenarios, overrides],
  );
  const projection = useProjection(inputs);
  const [baseResult, scenarioResult] = projection.results ?? [];
  const main = scenarioResult ?? baseResult;
  const years = Math.round(base.horizon_months / 12);

  const focus = base.goals.reduce((best, g, i) => (g.target > (base.goals[best]?.target ?? -1) ? i : best), 0);
  const focusGoal = base.goals[focus];

  const toggleScenario = (id: ScenarioId) =>
    void setParams({ scenario: scenarios.includes(id) ? scenarios.filter((s) => s !== id) : [...scenarios, id] });
  const custom = params.saving !== null || params.return !== null || params.inflation !== null;
  const savingMax = Math.max(20_000_000, Math.ceil((defaultSaving * 2) / 1_000_000) * 1_000_000);

  return (
    <div className="flex flex-col gap-5">

      <Card aria-labelledby="proj-title" className="flex flex-col gap-3">
        <div className="flex flex-wrap items-center justify-between gap-2">
          <h2 id="proj-title" className="font-extrabold">{t("chartTitle", { years })}</h2>
          <ViewToggle view={view} onChange={(v) => void setParams({ view: v })} />
        </div>
        {main ? (
          <ChartBlock baseResult={baseResult} scenarioResult={scenarioResult} view={view} locale={locale}
            focusIndex={focus} focusName={focusGoal?.name} />
        ) : (
          <div aria-busy className="flex h-[360px] items-center justify-center rounded-input bg-bg text-sm text-muted">
            {projection.status === "error" ? t("engineError", { error: projection.error }) : t("loading")}
          </div>
        )}
        {projection.status === "error" && main && <p role="alert" className="text-sm text-danger">{t("engineError", { error: projection.error })}</p>}
        <p className="text-xs text-muted">{view === "real" ? t("realHint") : t("model")}</p>
      </Card>

      {/* Placeholder kartu tujuan & grafik (h-[360px]) setinggi hasilnya di HP: hasil engine tidak menggeser layout (CLS). */}
      {!main && focusGoal && <div aria-hidden className="h-[100px] rounded-hero bg-hero" />}
      {main && focusGoal && (
        <FocusCard name={focusGoal.name} target={focusGoal.target} index={focus} main={main} baseResult={scenarioResult ? baseResult : undefined} years={years} locale={locale} />
      )}

      <Card aria-labelledby="scen-title" className="flex flex-col gap-3">
        <h2 id="scen-title" className="font-extrabold">{t("scenarios")}</h2>
        <div className="flex flex-col gap-2">
          <ScenarioToggle pressed={scenarios.includes("kpr")} onToggle={() => toggleScenario("kpr")} title={t("kpr")}
            desc={t("kprDesc", {
              price: fmt.compact(KPR_PRESET.price, 2), dp: fmt.pct(KPR_PRESET.down_payment, 0), costs: fmt.pct(KPR_PRESET.costs, 0),
              rate: fmt.pct(KPR_PRESET.annual_rate, 1), years: KPR_PRESET.years, reserve: base.goals[0]?.name ?? "",
            })} />
          <ScenarioToggle pressed={scenarios.includes("dip")} onToggle={() => toggleScenario("dip")}
            title={t("dip", { drop: fmt.pct(DIP_PRESET.drop, 0), year: DIP_PRESET.month.slice(0, 4) })}
            desc={t("dipDesc", { drop: fmt.pct(DIP_PRESET.drop, 0), month: formatMonthLong(DIP_PRESET.month, locale) })} />
          <ScenarioToggle pressed={scenarios.includes("wedding")} onToggle={() => toggleScenario("wedding")} title={t("wedding")}
            desc={t("weddingDesc", {
              cost: fmt.compact(overrides.weddingCost ?? WEDDING_PRESET.cost),
              month: formatMonthLong(overrides.weddingMonth ?? addMonths(base.start_month, WEDDING_PRESET.monthsFromStart), locale),
              extra: fmt.compact(WEDDING_PRESET.monthlyExtra),
            })} />
          <ScenarioToggle pressed={scenarios.includes("parents")} onToggle={() => toggleScenario("parents")} title={t("parents")}
            desc={t("parentsDesc", { amount: fmt.compact(overrides.parentsMonthly ?? PARENTS_PRESET.monthly, 1) })} />
        </div>
      </Card>

      {main?.kpr && <KprCard kpr={main.kpr} years={years} locale={locale} />}

      {main && (
        <MonteCarloCard input={inputs[inputs.length - 1]} expected={main} baseline={baseline} risk={params.risk}
          onRisk={(r) => void setParams({ risk: r })} view={view} years={years} locale={locale} />
      )}

      <Card aria-labelledby="assume-title" className="flex flex-col gap-4">
        <div className="flex items-center justify-between gap-2">
          <h2 id="assume-title" className="font-extrabold">{t("assumptions")}</h2>
          {custom && (
            <button type="button" onClick={() => void setParams({ saving: null, return: null, inflation: null })}
              className="min-h-11 rounded-full px-3 text-sm font-bold text-primary">
              {t("reset")}
            </button>
          )}
        </div>
        <Slider label={t("saving")} valueText={fmt.full(saving)} value={saving} min={0} max={savingMax} step={SAVING_STEP}
          onChange={(v) => void setParams({ saving: v })}
          hint={t("savingHint", {
            from: formatDate(baseline.average_from, locale, { month: "short" }), to: formatDate(baseline.average_to, locale, { month: "short", year: "numeric" }),
            income: formatMoneyCompact(baseline.monthly_income, locale), expense: formatMoneyCompact(baseline.monthly_expense, locale),
            installments: formatMoneyCompact(baseline.monthly_installments, locale),
          })} />
        <Slider label={t("return")} valueText={t("perYear", { pct: fmt.pct(annualReturn) })} value={annualReturn * 100} min={0} max={12} step={0.5}
          onChange={(v) => void setParams({ return: v })} hint={t("returnHint")} />
        <Slider label={t("inflation")} valueText={t("perYear", { pct: fmt.pct(inflation) })} value={inflation * 100} min={0} max={8} step={0.5}
          onChange={(v) => void setParams({ inflation: v })} hint={t("inflationHint")} />
      </Card>

      {main && <GoalsCard baseline={baseline} main={main} baseResult={scenarioResult ? baseResult : undefined} years={years} locale={locale} />}

      <p className="px-1 text-center text-xs text-muted">{t("disclaimer")}</p>
    </div>
  );
}

export function ChartBlock({ baseResult, scenarioResult, view, locale, focusIndex, focusName }: {
  baseResult: ProjectionResult;
  scenarioResult?: ProjectionResult;
  view: View;
  locale: AppLocale;
  focusIndex: number;
  focusName?: string;
}) {
  const t = useTranslations("Simulate");
  const tc = useTranslations("Charts");
  const fmt = useMoney(locale);
  const main = scenarioResult ?? baseResult;
  const months = main.points.map((p) => p.month);
  const pick = (r: ProjectionResult) => r.points.map((p) => p[view]);
  const series: ProjectionSeries[] = scenarioResult
    ? [{ id: "baseline", label: t("baseline"), values: pick(baseResult) }, { id: "scenario", label: t("withScenario"), values: pick(scenarioResult) }]
    : [{ id: "baseline", label: t("baseline"), values: pick(baseResult) }];

  const markers: ProjectionMarker[] = [];
  const kprMonth = main.kpr?.month;
  const focusHit = main.goals[focusIndex]?.month;
  if (kprMonth) markers.push({ index: months.indexOf(kprMonth), label: t("markerKpr") });
  else if (focusHit && focusName) markers.push({ index: months.indexOf(focusHit), label: t("marker", { goal: focusName }) });

  const end = main.points[main.points.length - 1];
  const rows = main.points
    .filter((_, i) => i % 12 === 0)
    .map((p, k) => {
      const b = baseResult.points[k * 12][view];
      const v = p[view];
      return scenarioResult ? [p.month.slice(0, 4), fmt.compact(b), fmt.compact(v), fmt.compact(v - b)] : [p.month.slice(0, 4), fmt.compact(v)];
    });

  return (
    <>
      <div>
        <p className="tabular text-2xl font-extrabold">{fmt.full(end[view])}</p>
        <p className="text-sm text-muted">{t("atMonth", { month: formatMonthLong(end.month, locale) })}</p>
      </div>
      {scenarioResult && (
        <ul className="flex flex-wrap gap-4 text-xs text-muted" aria-hidden>
          <li className="flex items-center gap-1.5"><span className="h-0.5 w-5 bg-primary" />{t("withScenario")}</li>
          <li className="flex items-center gap-1.5"><span className="h-0 w-5 border-t-2 border-dashed border-baseline" />{t("baseline")}</li>
        </ul>
      )}
      <ProjectionChart months={months} series={series} markers={markers} locale={locale}
        ariaLabel={`${t("chartTitle", { years: Math.round((months.length - 1) / 12) })}: ${fmt.full(end[view])}, ${formatMonthLong(end.month, locale)}`} />
      {main.first_shortfall && <p role="alert" className="rounded-input bg-danger-bg p-3 text-sm text-danger">{t("shortfall", { month: formatMonthLong(main.first_shortfall, locale) })}</p>}
      <DataTable summary={tc("viewTable")} caption={t("chartTitle", { years: Math.round((months.length - 1) / 12) })}
        head={scenarioResult ? [t("tableYear"), t("baseline"), t("withScenario"), t("tableDiff")] : [t("tableYear"), t(view)]} rows={rows} />
    </>
  );
}

function ViewToggle({ view, onChange }: { view: View; onChange: (v: View) => void }) {
  const t = useTranslations("Simulate");
  return (
    <div role="group" aria-label={t("viewLabel")} className="flex rounded-full bg-bg p-1 text-sm font-bold">
      {(["nominal", "real"] as const).map((v) => (
        <button key={v} type="button" aria-pressed={view === v} onClick={() => onChange(v)}
          className={`min-h-9 rounded-full px-3 ${view === v ? "bg-surface text-text shadow-sm" : "text-muted"}`}>
          {t(v)}
        </button>
      ))}
    </div>
  );
}

function ScenarioToggle({ pressed, onToggle, title, desc }: { pressed: boolean; onToggle: () => void; title: string; desc: string }) {
  return (
    <button type="button" aria-pressed={pressed} onClick={onToggle}
      className={`flex min-h-11 items-start gap-3 rounded-input border-2 p-3 text-left transition-colors ${pressed ? "border-primary bg-ok-bg/40" : "border-line"}`}>
      <span aria-hidden className={`mt-0.5 flex h-5 w-5 shrink-0 items-center justify-center rounded-md border-2 text-xs font-black ${pressed ? "border-primary bg-primary text-on-primary" : "border-baseline"}`}>
        {pressed ? "✓" : ""}
      </span>
      <span className="flex flex-col gap-0.5">
        <span className="font-bold">{title}</span>
        <span className="text-xs leading-relaxed text-muted">{desc}</span>
      </span>
    </button>
  );
}

function deltaText(t: ReturnType<typeof useTranslations<"Simulate">>, scenario: string | null, base: string | null | undefined): string | null {
  if (base === undefined) return null;
  if (!scenario) return base ? t("versusBaselineLost") : null;
  if (!base) return null;
  const n = monthsBetween(base, scenario);
  return n < 0 ? t("versusBaselineEarlier", { n: -n }) : t("versusBaseline", { n });
}

function FocusCard({ name, target, index, main, baseResult, years, locale }: {
  name: string;
  target: number;
  index: number;
  main: ProjectionResult;
  baseResult?: ProjectionResult;
  years: number;
  locale: AppLocale;
}) {
  const t = useTranslations("Simulate");
  const fmt = useMoney(locale);
  const hit = main.goals[index];
  const delta = deltaText(t, hit?.month ?? null, baseResult ? (baseResult.goals[index]?.month ?? null) : undefined);
  return (
    <section aria-live="polite" className="flex min-h-[100px] flex-col gap-1 rounded-hero bg-hero p-5 text-white">
      <p className="text-sm text-white/80">
        {hit?.month ? t("focusReady", { goal: name, target: fmt.compact(target) }) : t("focusNever", { goal: name, target: fmt.compact(target), years })}
      </p>
      {hit?.month && <p className="text-3xl font-extrabold">{formatMonthLong(hit.month, locale)}</p>}
      {delta && <p className="text-sm font-semibold text-mint">{delta}</p>}
    </section>
  );
}

function KprCard({ kpr, years, locale }: { kpr: NonNullable<ProjectionResult["kpr"]>; years: number; locale: AppLocale }) {
  const t = useTranslations("Simulate");
  const fmt = useMoney(locale);
  if (!kpr.month) {
    return (
      <Card className="flex flex-col gap-1">
        <h2 className="font-extrabold">{t("kprTitle")}</h2>
        <p className="text-sm text-muted">{t("kprNever", { years })}</p>
      </Card>
    );
  }
  const zone = ratioZone(kpr.installment_ratio);
  const zoneText = { ok: t("kprRatioOk"), warn: t("kprRatioWarn"), danger: t("kprRatioDanger") }[zone];
  const tone = { ok: "bg-ok-bg text-ok-fg", warn: "bg-warn-bg text-warn-fg", danger: "bg-danger-bg text-danger" }[zone];
  return (
    <Card className="flex flex-col gap-3">
      <div className="flex flex-col gap-0.5">
        <h2 className="font-extrabold">{t("kprTitle")}</h2>
        <p className="tabular text-2xl font-extrabold">{t("kprMonthly", { amount: fmt.full(kpr.monthly) })}</p>
      </div>
      <p className="text-sm text-muted">{t("kprWhen", { month: formatMonthLong(kpr.month, locale), price: fmt.compact(kpr.price, 2), upfront: fmt.compact(kpr.upfront) })}</p>
      {kpr.installment_ratio > 0 && (
        <p className={`rounded-input p-3 text-sm ${tone}`}>
          <strong>{t("kprRatio", { pct: fmt.pct(kpr.installment_ratio, 0) })}</strong> {zoneText}
        </p>
      )}
    </Card>
  );
}

function GoalsCard({ baseline, main, baseResult, years, locale }: {
  baseline: SimulationBaseline;
  main: ProjectionResult;
  baseResult?: ProjectionResult;
  years: number;
  locale: AppLocale;
}) {
  const t = useTranslations("Simulate");
  const fmt = useMoney(locale);
  return (
    <Card aria-labelledby="goals-title" className="flex flex-col gap-3">
      <h2 id="goals-title" className="font-extrabold">{t("goals")}</h2>
      <ul className="flex flex-col divide-y divide-line">
        {baseline.goals.map((g, i) => {
          const hit = main.goals[i];
          const target = g.target_date ? fmt.month(g.target_date.slice(0, 7)) : null;
          const delta = deltaText(t, hit?.month ?? null, baseResult ? (baseResult.goals[i]?.month ?? null) : undefined);
          return (
            <li key={g.id} className="flex flex-col gap-1.5 py-3 first:pt-0 last:pb-0">
              <div className="flex items-baseline justify-between gap-3">
                <span className="font-bold">{g.name}</span>
                <span className="tabular text-sm text-muted">{formatMoneyCompact(g.target, locale)}</span>
              </div>
              <Meter fraction={g.progress} label={t("goalSaved", { saved: formatMoney(g.saved, "IDR", locale), target: formatMoney(g.target, "IDR", locale) })} />
              <p className="text-xs text-muted">{t("goalSaved", { saved: formatMoneyCompact(g.saved, locale), target: formatMoneyCompact(g.target, locale) })}</p>
              <p className="text-sm">
                {hit?.month ? (
                  <>
                    <span className="font-semibold">{t("goalHit", { month: formatMonthLong(hit.month, locale) })}</span>
                    {target && <span className={hit.on_track ? "text-ok-fg" : "text-warn-fg"}> · {hit.on_track ? t("goalOnTrack", { target }) : t("goalLate", { target })}</span>}
                  </>
                ) : (
                  <span className="text-warn-fg">{t("goalNever", { years })}</span>
                )}
              </p>
              {delta && <p className="text-xs text-muted">{delta}</p>}
            </li>
          );
        })}
      </ul>
      <p className="text-xs text-muted">{t("goalOrder")}</p>
    </Card>
  );
}

/** Dirender di shell statis halaman (simulate/page.tsx); hanya membaca URL saat diklik. */
export function ShareButton() {
  const t = useTranslations("Simulate");
  const [copied, setCopied] = useState(false);
  const share = async () => {
    const url = window.location.href;
    if (navigator.share) {
      await navigator.share({ title: t("shareTitle"), url }).catch(() => {});
      return;
    }
    await navigator.clipboard.writeText(url);
    setCopied(true);
    setTimeout(() => setCopied(false), 2000);
  };
  return (
    <button type="button" onClick={() => void share()} className="flex min-h-11 shrink-0 items-center rounded-full border border-primary px-4 text-sm font-bold text-primary">
      <span aria-live="polite">{copied ? t("copied") : t("share")}</span>
    </button>
  );
}

function MonteCarloCard({ input, expected, baseline, risk, onRisk, view, years, locale }: {
  input: ScenarioInput;
  expected: ProjectionResult;
  baseline: SimulationBaseline;
  risk: Risk;
  onRisk: (r: Risk) => void;
  view: View;
  years: number;
  locale: AppLocale;
}) {
  const t = useTranslations("Simulate");
  const tc = useTranslations("Charts");
  const fmt = useMoney(locale);
  const options = useMemo(() => monteCarloOptions(input, risk), [input, risk]);
  const mc = useMonteCarlo(options);
  const r = mc.results;
  const real = view === "real";
  const bands = r?.bands.map((b) => (real ? { p10: b.real_p10, p50: b.real_p50, p90: b.real_p90 } : b));
  const labels = { p10: t("mcP10"), p50: t("mcMedian"), p90: t("mcP90"), expected: t("mcExpected") };
  const chance = (p: number) => fmt.pct(p, 0);

  return (
    <Card aria-labelledby="mc-title" className="flex flex-col gap-3">
      <div className="flex flex-col gap-0.5">
        <h2 id="mc-title" className="font-extrabold">{t("mcTitle")}</h2>
        <p className="text-sm text-muted">{t("mcSubtitle", { paths: MC_PATHS.toLocaleString(locale === "id" ? "id-ID" : "en-US"), ret: fmt.pct(input.annual_return) })}</p>
      </div>
      <div role="group" aria-label={t("mcRisk")} className="flex flex-wrap items-center gap-2 text-sm">
        <span className="font-bold">{t("mcRisk")}</span>
        <div className="flex rounded-full bg-bg p-1 font-bold">
          {RISKS.map((k) => (
            <button key={k} type="button" aria-pressed={risk === k} onClick={() => onRisk(k)}
              className={`min-h-9 rounded-full px-3 ${risk === k ? "bg-surface text-text shadow-sm" : "text-muted"}`}>
              {t(`risk_${k}`, { vol: fmt.pct(RISK_VOLATILITY[k], 0) })}
            </button>
          ))}
        </div>
      </div>

      {r && bands ? (
        <>
          <ul className="flex flex-wrap gap-4 text-xs text-muted" aria-hidden>
            <li className="flex items-center gap-1.5"><span className="h-3 w-5 rounded-sm bg-primary/20" />{t("mcBand")}</li>
            <li className="flex items-center gap-1.5"><span className="h-0.5 w-5 bg-primary" />{t("mcMedian")}</li>
            <li className="flex items-center gap-1.5"><span className="h-0 w-5 border-t-2 border-dashed border-baseline" />{t("mcExpected")}</li>
          </ul>
          <FanChart months={r.bands.map((b) => b.month)} bands={bands} expected={expected.points.map((p) => p[view])} labels={labels} locale={locale}
            ariaLabel={t("mcAria", {
              years, low: fmt.full(bands[bands.length - 1].p10), high: fmt.full(bands[bands.length - 1].p90), mid: fmt.full(bands[bands.length - 1].p50),
            })} />
          <ul className="flex flex-col divide-y divide-line" aria-live="polite">
            {baseline.goals.map((g, i) => {
              const c = r.goals[i];
              if (!c) return null;
              const by = g.target_date ? t("mcGoalBy", { target: fmt.month(g.target_date.slice(0, 7)) }) : t("mcGoalWithin", { years });
              return (
                <li key={g.id} className="flex flex-col gap-1.5 py-2.5 first:pt-0 last:pb-0">
                  <div className="flex items-baseline justify-between gap-3">
                    <span className="font-bold">{g.name}</span>
                    <span className="tabular font-extrabold">{chance(c.probability)}</span>
                  </div>
                  <Meter fraction={String(c.probability)} label={`${g.name}: ${t("mcChance", { pct: chance(c.probability), by })}`} />
                  <p className="text-xs text-muted">
                    {t("mcChance", { pct: chance(c.probability), by })}
                    {c.p50_month && ` · ${t("mcMedianMonth", { month: formatMonthLong(c.p50_month, locale) })}`}
                  </p>
                </li>
              );
            })}
          </ul>
          {r.kpr && <p className="rounded-input bg-bg p-3 text-sm">{t("mcKpr", { pct: chance(r.kpr.probability), years })}</p>}
          {r.shortfall_probability > 0 && (
            <p role="alert" className="rounded-input bg-danger-bg p-3 text-sm text-danger">{t("mcShortfall", { pct: chance(r.shortfall_probability) })}</p>
          )}
          <DataTable summary={tc("viewTable")} caption={t("mcTitle")} head={[t("tableYear"), t("mcP10"), t("mcMedian"), t("mcP90")]}
            rows={bands.filter((_, i) => i % 12 === 0).map((b, k) => [r.bands[k * 12].month.slice(0, 4), fmt.compact(b.p10), fmt.compact(b.p50), fmt.compact(b.p90)])} />
        </>
      ) : (
        <div aria-busy className="flex h-[220px] items-center justify-center rounded-input bg-bg text-sm text-muted">
          {mc.status === "error" ? t("engineError", { error: mc.error }) : t("loading")}
        </div>
      )}
      <p className="text-xs text-muted">{t("mcNote")}</p>
    </Card>
  );
}
