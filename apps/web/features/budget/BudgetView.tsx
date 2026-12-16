import { getTranslations } from "next-intl/server";
import type { EnvelopeMonth, EnvelopeMonthView, Rule, RuleAction } from "@kira/api-client";
import { abs, formatMoney, formatPercent, isNegative, type AppLocale } from "@/lib/money";
import { formatDate, formatMonthLong, shiftMonth } from "@/lib/format/date";
import { api, unwrap } from "@/lib/api/server";
import { getSession } from "@/lib/auth/session";
import { Link } from "@/i18n/navigation";
import { Card, ErrorNote, PageTitle, SectionTitle } from "@/components/ui/Card";
import { Meter } from "@/components/ui/Meter";
import { ZoneBadge } from "@/components/ui/ZoneBadge";
import { RulePreviewPanel } from "./RulePreviewPanel";
import { EnvelopeEditor } from "./EnvelopeEditor";
import { AddEnvelope } from "./AddEnvelope";

/** Nominal server ("2500000.0000") → rupiah utuh sebagai digit untuk MoneyInput; nol = kosong. */
const wholeDigits = (amount: string) => amount.split(".")[0].replace(/^-/, "").replace(/^0+$/, "");
const isZeroAmount = (amount: string) => /^-?0+(\.0+)?$/.test(amount);

/** Data yang dibutuhkan editor amplop; undefined untuk demo (hanya-baca). */
type EditContext = { month: string; order: string[]; all: { id: string; name: string }[]; unassignedId: string };

/** Halaman Anggaran (TD §11): Belum dialokasikan, aturan gajian + dry-run, amplop termasuk yang jebol. */
export async function BudgetView({ locale, month: requested }: { locale: AppLocale; month?: string }) {
  const t = await getTranslations("Budget");
  let view: EnvelopeMonthView, rules: Rule[], canEdit: boolean;
  try {
    [view, { rules }, canEdit] = await Promise.all([
      unwrap(api().GET("/v1/envelopes", { params: { query: requested ? { month: requested } : {} } })),
      unwrap(api().GET("/v1/rules")),
      getSession().then(Boolean), // demo (tanpa sesi) hanya-baca: tanpa editor
    ]);
  } catch {
    return <ErrorNote>{t("loadError")}</ErrorNote>;
  }
  const money = (a: string) => formatMoney(a, "IDR", locale);
  const spending = view.envelopes.filter((e) => e.kind === "spending");
  const goals = view.envelopes.filter((e) => e.kind === "goal");
  const monthKey = view.month.slice(0, 7);
  const month = formatMonthLong(monthKey, locale);
  const edit: EditContext | undefined = canEdit
    ? { month: monthKey, order: [...spending, ...goals].map((e) => e.id), all: view.envelopes.map(({ id, name }) => ({ id, name })), unassignedId: view.unassigned_id }
    : undefined;
  const navLink = "flex min-h-11 min-w-11 items-center justify-center rounded-full border border-line px-3 text-sm font-bold hover:bg-surface";

  return (
    <>
      <div className="flex items-end justify-between gap-3">
        <div>
          <PageTitle>{t("title")}</PageTitle>
          <p className="text-sm text-muted" aria-live="polite">{month}</p>
        </div>
        <nav aria-label={t("monthNav")} className="flex gap-2">
          <Link href={`/budget?month=${shiftMonth(monthKey, -1)}`} className={navLink} aria-label={t("prevMonth")}>‹</Link>
          <Link href={`/budget?month=${shiftMonth(monthKey, 1)}`} className={navLink} aria-label={t("nextMonth")}>›</Link>
        </nav>
      </div>

      <section aria-labelledby="unassigned-title" className="flex flex-col gap-3 rounded-hero bg-hero p-6 text-white">
        <h2 id="unassigned-title" className="text-sm font-medium text-white/80">{t("unassigned")}</h2>
        <p className="tabular text-4xl font-extrabold tracking-tight">{money(view.unassigned)}</p>
        <p className="text-sm leading-relaxed text-white/80">{t("unassignedHint")}</p>
        <p className="tabular border-t border-white/15 pt-3 text-xs leading-relaxed text-white/75">
          {t("booksCheck", {
            // Nominal penuh, bukan ringkas: pembulatan "jt" bisa membuat penjumlahannya tampak meleset.
            unassigned: money(view.unassigned),
            envelopes: money(view.envelopes_total),
            total: money(view.on_budget_total),
          })}
        </p>
      </section>

      {rules.map((r) => <RuleCard key={r.id} rule={r} locale={locale} />)}

      <EnvelopeSection title={t("spendingTitle")} envelopes={spending} locale={locale} edit={edit} month={month} />
      <EnvelopeSection title={t("goalsTitle")} envelopes={goals} locale={locale} edit={edit} month={month} />
      {canEdit && <AddEnvelope />}

      <p className="text-center text-xs text-muted">{t("footnote")}</p>
    </>
  );
}

async function RuleCard({ rule, locale }: { rule: Rule; locale: AppLocale }) {
  const t = await getTranslations("Budget");
  const money = (a: string) => formatMoney(a, "IDR", locale);
  const last = rule.runs[0];
  const describe = (a: RuleAction) => {
    switch (a.type) {
      case "fund_budgets":
        return a.month_offset === 1 ? t("action_fund_next") : t("action_fund_this");
      case "allocate_fixed":
        return t("action_fixed", { amount: money(a.amount ?? "0"), envelope: a.envelope_name ?? "" });
      case "allocate_pct":
        return t("action_pct", { pct: formatPercent(a.fraction ?? "0", locale, 1), envelope: a.envelope_name ?? "" });
      case "allocate_rest_pct":
        return t("action_rest_pct", { pct: formatPercent(a.fraction ?? "0", locale, 1), envelope: a.envelope_name ?? "" });
    }
  };
  return (
    <Card aria-labelledby={`rule-${rule.id}`} className="flex flex-col gap-4">
      <div className="flex flex-col gap-1">
        <p className="text-xs font-bold uppercase tracking-wide text-primary">{t("ruleEyebrow")}</p>
        <SectionTitle id={`rule-${rule.id}`}>{rule.name}</SectionTitle>
        <p className="text-sm text-muted">{t("ruleTrigger", { account: rule.income_account_name })}</p>
      </div>
      <ol className="flex list-decimal flex-col gap-1.5 pl-5 text-sm marker:font-bold marker:text-muted">
        {rule.actions.map((a, i) => <li key={i}>{describe(a)}</li>)}
      </ol>
      {last && (
        <div className="flex flex-col gap-2 rounded-sm bg-bg p-3">
          <div className="flex items-center justify-between gap-2">
            <p className="text-sm font-semibold">{t("lastRun", { date: formatDate(last.date, locale) })}</p>
            <ZoneBadge zone="ok" label={t("onceBadge")} />
          </div>
          <p className="text-sm text-muted">{t("lastRunText", { allocated: money(last.allocated), leftover: money(last.leftover) })}</p>
          <details className="text-sm">
            <summary className="flex min-h-11 cursor-pointer items-center font-semibold text-primary">{t("history", { count: rule.runs.length })}</summary>
            <ul className="divide-y divide-line">
              {rule.runs.map((run) => (
                <li key={run.id} className="flex justify-between gap-3 py-1.5">
                  <span>{formatDate(run.date, locale)}</span>
                  <span className="tabular">{money(run.allocated)}</span>
                </li>
              ))}
            </ul>
          </details>
        </div>
      )}
      <RulePreviewPanel ruleId={rule.id} locale={locale} />
    </Card>
  );
}

async function EnvelopeSection({ title, envelopes, locale, edit, month }: { title: string; envelopes: EnvelopeMonth[]; locale: AppLocale; edit?: EditContext; month: string }) {
  const t = await getTranslations("Budget");
  if (envelopes.length === 0) return null;
  const money = (a: string) => formatMoney(a, "IDR", locale);
  return (
    <section aria-label={title} className="flex flex-col gap-2">
      <SectionTitle>{title}</SectionTitle>
      <ul className="divide-y divide-line overflow-hidden rounded-card bg-surface">
        {envelopes.map((e) => {
          const over = isNegative(e.balance);
          const spent = abs(isNegative(e.activity) ? e.activity : "0");
          return (
            <li key={e.id} className="flex flex-col gap-2 px-5 py-3.5">
              <div className="flex items-start justify-between gap-3">
                <div className="flex min-w-0 flex-col gap-1">
                  <span className="truncate font-semibold">{e.name}</span>
                  {over && <ZoneBadge zone="danger" label={t("overBadge", { amount: money(abs(e.balance)) })} />}
                </div>
                <span className={`tabular shrink-0 font-bold ${over ? "text-danger" : ""}`}>{money(e.balance)}</span>
              </div>
              {e.kind === "spending" && e.used !== undefined && (
                <>
                  <Meter fraction={e.used} tone={over ? "danger" : "primary"}
                    label={t("usedAria", { spent: money(spent), budget: money(e.budgeted) })} />
                  <p className="tabular text-xs text-muted">{t("usedText", { spent: money(spent), budget: money(e.budgeted) })}</p>
                </>
              )}
              {edit && (
                <details className="group">
                  <summary className="flex min-h-11 cursor-pointer items-center text-sm font-semibold text-primary">
                    {t("manage.open", { name: e.name })}
                  </summary>
                  <EnvelopeEditor
                    env={{ id: e.id, name: e.name, kind: e.kind, budgeted: wholeDigits(e.budgeted), isZero: isZeroAmount(e.balance) }}
                    month={edit.month} monthLabel={month} order={edit.order} unassignedId={edit.unassignedId}
                    others={edit.all.filter((o) => o.id !== e.id)} />
                </details>
              )}
            </li>
          );
        })}
      </ul>
    </section>
  );
}

export function BudgetSkeleton() {
  return (
    <div aria-hidden className="flex animate-pulse flex-col gap-5">
      <div className="h-12 w-40 rounded-lg bg-line" />
      <div className="h-44 rounded-hero bg-hero/80" />
      <div className="h-72 rounded-card bg-surface" />
      <div className="h-96 rounded-card bg-surface" />
    </div>
  );
}
