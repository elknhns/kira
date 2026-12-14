"use client";

import type { ReactNode } from "react";
import { useTranslations } from "next-intl";
import { Meter } from "@/components/ui/Meter";
import { ZoneBadge } from "@/components/ui/ZoneBadge";
import { FanChart } from "@/components/charts/FanChart";
import { ChartBlock } from "@/features/sim/SimulatorView";
import { Link } from "@/i18n/navigation";
import { DIP_PRESET, RISK_VOLATILITY, type ScenarioId } from "@/lib/engine/scenarios";
import { formatMonthLong } from "@/lib/format/date";
import { formatMoney, formatMoneyCompact, formatPercent, formatRate, type AppLocale } from "@/lib/money";
import type { KiraTools } from "./tools";

// Kartu hasil tool di dalam chat (generative UI, TD §8.2). Angka di kartu berasal langsung dari
// output tool, bukan dari teks model. Proyeksi memakai ChartBlock yang sama dengan simulator.

type View<K extends keyof KiraTools> = KiraTools[K]["output"]["view"];

function Frame({ title, children, href, hrefLabel }: { title: string; children: ReactNode; href: Parameters<typeof Link>[0]["href"]; hrefLabel: string }) {
  return (
    <section className="flex flex-col gap-3 rounded-card border border-line bg-bg p-4">
      <h3 className="text-sm font-extrabold">{title}</h3>
      {children}
      <Link href={href} className="flex min-h-11 w-fit items-center rounded-full border border-primary px-4 text-sm font-bold text-primary hover:bg-primary hover:text-on-primary">
        {hrefLabel}
      </Link>
    </section>
  );
}

function Rows({ rows }: { rows: [string, string][] }) {
  return (
    <dl className="grid grid-cols-[1fr_auto] gap-x-4 gap-y-1.5 text-sm">
      {rows.map(([k, v]) => (
        <div key={k} className="contents">
          <dt className="text-muted">{k}</dt>
          <dd className="tabular text-right font-bold">{v}</dd>
        </div>
      ))}
    </dl>
  );
}

export function NetWorthCard({ view, locale }: { view: View<"get_net_worth">; locale: AppLocale }) {
  const t = useTranslations("Kira");
  const m = (a: string) => formatMoney(a, "IDR", locale);
  return (
    <Frame title={t("cardNetWorth")} href="/" hrefLabel={t("openHome")}>
      <p className="tabular text-2xl font-extrabold">{m(view.net_worth)}</p>
      <Rows rows={[[t("assets"), m(view.assets)], [t("liabilities"), m(view.liabilities)], [t("liquid"), m(view.liquid)]]} />
    </Frame>
  );
}

export function CashflowCard({ view, locale }: { view: View<"get_cashflow">; locale: AppLocale }) {
  const t = useTranslations("Kira");
  const c = (a: string) => formatMoneyCompact(a, locale);
  return (
    <Frame title={t("cardCashflow", { month: formatMonthLong(view.month, locale) })} href="/" hrefLabel={t("openHome")}>
      <Rows rows={[
        [t("income"), c(view.income)],
        [t("expense"), c(view.expense)],
        [t("saved"), view.saved_rate ? `${c(view.saved)} · ${formatPercent(view.saved_rate, locale)}` : c(view.saved)],
      ]} />
      {view.expenses.length > 0 && (
        <>
          <h4 className="text-xs font-bold text-muted">{t("topExpenses")}</h4>
          <Rows rows={view.expenses.slice(0, 5).map((e) => [e.category, c(e.amount)] as [string, string])} />
        </>
      )}
    </Frame>
  );
}

export function GoalsCard({ view, locale }: { view: View<"list_goals">; locale: AppLocale }) {
  const t = useTranslations("Kira");
  const c = (a: string) => formatMoneyCompact(a, locale);
  return (
    <Frame title={t("cardGoals")} href="/simulate" hrefLabel={t("openSimulator")}>
      <ul className="flex flex-col gap-3">
        {view.goals.map((g) => {
          const pct = formatPercent(g.progress, locale);
          return (
            <li key={g.name} className="flex flex-col gap-1.5">
              <div className="flex justify-between gap-3 text-sm">
                <span className="font-bold">{g.name}</span>
                <span className="tabular text-muted">{c(g.saved)} / {c(g.target)}</span>
              </div>
              <Meter fraction={g.progress} label={t("progress", { goal: g.name, pct })} />
            </li>
          );
        })}
      </ul>
    </Frame>
  );
}

export function DebtsCard({ view, locale }: { view: View<"get_debts_and_limits">; locale: AppLocale }) {
  const t = useTranslations("Kira");
  const td = useTranslations("Debts");
  const m = (a: string) => formatMoney(a, "IDR", locale);
  return (
    <Frame title={td("ratioTitle")} href={{ pathname: "/accounts", query: { tab: "debts" } }} hrefLabel={t("openDebts")}>
      {view.installment_ratio && view.zone && (
        <div className="flex items-center justify-between gap-3">
          <ZoneBadge zone={view.zone} label={td(`zone_${view.zone}`)} />
          <p className="tabular text-2xl font-extrabold">{formatPercent(view.installment_ratio, locale)}</p>
        </div>
      )}
      <Rows rows={[
        [t("installmentsPerMonth"), m(view.monthly_installments)],
        [t("income"), m(view.monthly_income)],
        [t("headroom"), m(view.headroom_to_30pct)],
        [t("totalDebt"), m(view.total_debt)],
      ]} />
    </Frame>
  );
}

export function BudgetCard({ view, locale }: { view: View<"get_budget_status">; locale: AppLocale }) {
  const t = useTranslations("Kira");
  const c = (a: string) => formatMoneyCompact(a, locale);
  const spending = view.envelopes.filter((e) => e.kind === "spending");
  return (
    <Frame title={t("cardBudget", { month: formatMonthLong(view.month, locale) })} href="/budget" hrefLabel={t("openBudget")}>
      <ul className="flex flex-col gap-3">
        {spending.map((e) => (
          <li key={e.name} className="flex flex-col gap-1.5">
            <div className="flex justify-between gap-3 text-sm">
              <span className="font-bold">{e.name}</span>
              <span className="tabular text-muted">{t("leftOf", { left: c(e.balance), budget: c(e.budgeted) })}</span>
            </div>
            {e.used && <Meter fraction={e.used} tone={Number(e.used) > 1 ? "danger" : "primary"} label={t("used", { name: e.name, pct: formatPercent(e.used, locale) })} />}
          </li>
        ))}
      </ul>
      <Rows rows={[[t("unassigned"), c(view.unassigned)]]} />
    </Frame>
  );
}

export function MarketCard({ view, locale }: { view: View<"get_market_snapshot">; locale: AppLocale }) {
  const t = useTranslations("Kira");
  const rows: [string, string][] = [];
  if (view.usd_idr) rows.push([t("usdIdr", { date: view.usd_idr.date }), formatMoney(view.usd_idr.rate, "IDR", locale)]);
  if (view.bi_rate) rows.push([t("biRate", { date: view.bi_rate.effective_date }), formatRate(view.bi_rate.rate_pct, locale)]);
  return (
    <Frame title={t("cardMarket")} href="/" hrefLabel={t("openHome")}>
      {rows.length ? <Rows rows={rows} /> : <p className="text-sm text-muted">{t("marketEmpty")}</p>}
    </Frame>
  );
}

export function ProjectionCard({ view, locale }: { view: View<"run_projection">; locale: AppLocale }) {
  const t = useTranslations("Kira");
  const ts = useTranslations("Simulate");
  const focus = view.goals.reduce((best, g, i) => (g.target > (view.goals[best]?.target ?? -1) ? i : best), 0);
  const p = view.params;
  const scenarioNames = p.scenarios.map((s) => scenarioName(ts, s, locale));
  return (
    <Frame title={t("cardProjection")} href={{ pathname: "/simulate", query: view.query }} hrefLabel={t("openInSimulator")}>
      <p className="text-xs text-muted">
        {t("assumptions", {
          saving: formatMoneyCompact(String(p.saving), locale),
          ret: formatPercent(String(p.annualReturn), locale, 1),
          inflation: formatPercent(String(p.inflation), locale, 1),
        })}
        {scenarioNames.length > 0 && ` · ${scenarioNames.join(", ")}`}
      </p>
      <ChartBlock baseResult={view.baseline} scenarioResult={view.scenario ?? undefined} view="nominal" locale={locale}
        focusIndex={focus} focusName={view.goals[focus]?.name} />
    </Frame>
  );
}

function scenarioName(ts: ReturnType<typeof useTranslations<"Simulate">>, s: ScenarioId, locale: AppLocale): string {
  if (s === "dip") return ts("dip", { drop: formatPercent(String(DIP_PRESET.drop), locale, 0), year: DIP_PRESET.month.slice(0, 4) });
  return ts(s);
}

export function HealthCard({ view, locale }: { view: View<"get_financial_health">; locale: AppLocale }) {
  const t = useTranslations("Kira");
  const td = useTranslations("Debts");
  const value = (c: (typeof view.checks)[number]) =>
    c.value === null ? "–" : c.unit === "months" ? t("healthMonths", { n: Number(c.value).toLocaleString(locale === "id" ? "id-ID" : "en-US", { maximumFractionDigits: 1 }) }) : formatPercent(c.value, locale, 0);
  const target = (c: (typeof view.checks)[number]) =>
    c.unit === "months"
      ? t("healthTargetMonths", { n: c.ok_threshold })
      : t(c.higher_is_better ? "healthTargetAtLeast" : "healthTargetBelow", { pct: formatPercent(c.ok_threshold, locale, 0) });
  return (
    <Frame title={t("cardHealth")} href="/" hrefLabel={t("openHome")}>
      <ul className="flex flex-col divide-y divide-line">
        {view.checks.map((c) => (
          <li key={c.id} className="flex items-center justify-between gap-3 py-2.5 first:pt-0 last:pb-0">
            <div className="flex flex-col gap-0.5">
              <span className="text-sm font-bold">{t(`health_${c.id}`)}</span>
              <span className="text-xs text-muted">{target(c)}</span>
            </div>
            <div className="flex items-center gap-2">
              <span className="tabular font-extrabold">{value(c)}</span>
              {c.zone && <ZoneBadge zone={c.zone} label={td(`zone_${c.zone}`)} />}
            </div>
          </li>
        ))}
      </ul>
    </Frame>
  );
}

export function MonteCarloCard({ view, locale }: { view: View<"run_monte_carlo">; locale: AppLocale }) {
  const t = useTranslations("Kira");
  const ts = useTranslations("Simulate");
  const r = view.result;
  const p = view.params;
  const pctOf = (v: number) => formatPercent(String(v), locale, 0);
  const end = r.bands[r.bands.length - 1];
  const years = Math.round((r.bands.length - 1) / 12);
  return (
    <Frame title={t("cardMonteCarlo")} href={{ pathname: "/simulate", query: view.query }} hrefLabel={t("openInSimulator")}>
      <p className="text-xs text-muted">
        {t("assumptions", {
          saving: formatMoneyCompact(String(p.saving), locale),
          ret: formatPercent(String(p.annualReturn), locale, 1),
          inflation: formatPercent(String(p.inflation), locale, 1),
        })}
        {` · ${ts(`risk_${view.risk}`, { vol: pctOf(RISK_VOLATILITY[view.risk]) })}`}
        {p.scenarios.length > 0 && ` · ${p.scenarios.map((s) => scenarioName(ts, s, locale)).join(", ")}`}
      </p>
      <FanChart months={r.bands.map((b) => b.month)} bands={r.bands} locale={locale}
        labels={{ p10: ts("mcP10"), p50: ts("mcMedian"), p90: ts("mcP90"), expected: ts("mcExpected") }}
        ariaLabel={ts("mcAria", {
          years,
          low: formatMoney(String(end.p10), "IDR", locale), high: formatMoney(String(end.p90), "IDR", locale), mid: formatMoney(String(end.p50), "IDR", locale),
        })} />
      <ul className="flex flex-col gap-2">
        {view.goals.map((g, i) => {
          const c = r.goals[i];
          if (!c) return null;
          const by = g.target_date ? ts("mcGoalBy", { target: formatMonthLong(g.target_date, locale) }) : ts("mcGoalWithin", { years });
          return (
            <li key={g.id} className="flex flex-col gap-1">
              <div className="flex items-baseline justify-between gap-3 text-sm">
                <span className="font-bold">{g.name}</span>
                <span className="tabular font-extrabold">{pctOf(c.probability)}</span>
              </div>
              <Meter fraction={String(c.probability)} label={`${g.name}: ${ts("mcChance", { pct: pctOf(c.probability), by })}`} />
              <span className="text-xs text-muted">{ts("mcChance", { pct: pctOf(c.probability), by })}</span>
            </li>
          );
        })}
      </ul>
      {r.kpr && <p className="text-sm">{ts("mcKpr", { pct: pctOf(r.kpr.probability), years })}</p>}
      {r.shortfall_probability > 0 && <p className="rounded-input bg-danger-bg p-3 text-sm text-danger">{ts("mcShortfall", { pct: pctOf(r.shortfall_probability) })}</p>}
    </Frame>
  );
}
