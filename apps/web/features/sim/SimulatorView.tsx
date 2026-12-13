"use client";

import { useMemo, useState } from "react";
import { useTranslations } from "next-intl";
import type { SimulationBaseline } from "@kira/api-client";
import { ProjectionChart, type ProjectionMarker, type ProjectionSeries } from "@/components/charts/ProjectionChart";
import { Card, PageTitle } from "@/components/ui/Card";
import { DataTable } from "@/components/ui/DataTable";
import { Meter } from "@/components/ui/Meter";
import { Slider } from "@/components/ui/Slider";
import { useSimParams, type View } from "@/lib/engine/params";
import { DIP_PRESET, KPR_PRESET, buildInputs, monthsBetween, ratioZone, type ScenarioId } from "@/lib/engine/scenarios";
import type { ProjectionResult } from "@/lib/engine/types";
import { useProjection } from "@/lib/engine/useProjection";
import { formatDate, formatMonthLong } from "@/lib/format/date";
import { formatMoney, formatMoneyCompact, formatPercent, type AppLocale } from "@/lib/money";

const SAVING_STEP = 50_000;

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

  const defaultSaving = Math.round(base.monthly_saving / SAVING_STEP) * SAVING_STEP;
  const saving = params.saving ?? defaultSaving;
  const annualReturn = (params.return ?? base.annual_return * 100) / 100;
  const inflation = (params.inflation ?? base.inflation * 100) / 100;
  const scenarios = params.scenario;
  const view = params.view;

  const inputs = useMemo(
    () => buildInputs(base, { saving, annualReturn, inflation, scenarios }),
    [base, saving, annualReturn, inflation, scenarios],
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
      <header className="flex items-start justify-between gap-3">
        <div className="flex flex-col gap-1">
          <PageTitle>{t("title")}</PageTitle>
          <p className="text-sm text-muted">{t("subtitle")}</p>
        </div>
        <ShareButton />
      </header>

      <Card aria-labelledby="proj-title" className="flex flex-col gap-3">
        <div className="flex flex-wrap items-center justify-between gap-2">
          <h2 id="proj-title" className="font-extrabold">{t("chartTitle", { years })}</h2>
          <ViewToggle view={view} onChange={(v) => void setParams({ view: v })} />
        </div>
        {main ? (
          <ChartBlock baseResult={baseResult} scenarioResult={scenarioResult} view={view} locale={locale}
            focusIndex={focus} focusName={focusGoal?.name} />
        ) : (
          <div aria-busy className="flex h-[300px] items-center justify-center rounded-input bg-bg text-sm text-muted">
            {projection.status === "error" ? t("engineError", { error: projection.error }) : t("loading")}
          </div>
        )}
        {projection.status === "error" && main && <p role="alert" className="text-sm text-danger">{t("engineError", { error: projection.error })}</p>}
        <p className="text-xs text-muted">{view === "real" ? t("realHint") : t("model")}</p>
      </Card>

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
          <p className="px-1 text-xs text-muted">{t("moreSoon")}</p>
        </div>
      </Card>

      {main?.kpr && <KprCard kpr={main.kpr} years={years} locale={locale} />}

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

function ChartBlock({ baseResult, scenarioResult, view, locale, focusIndex, focusName }: {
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
      <span aria-hidden className={`mt-0.5 flex h-5 w-5 shrink-0 items-center justify-center rounded-md border-2 text-xs font-black ${pressed ? "border-primary bg-primary text-white" : "border-baseline"}`}>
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
    <section aria-live="polite" className="flex flex-col gap-1 rounded-hero bg-hero p-5 text-white">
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

function ShareButton() {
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
