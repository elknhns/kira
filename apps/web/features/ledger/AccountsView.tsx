import { getTranslations } from "next-intl/server";
import type { Account, Debts, NetWorth } from "@kira/api-client";
import { Link } from "@/i18n/navigation";
import { api, unwrap } from "@/lib/api/server";
import { getSession } from "@/lib/auth/session";
import { formatMoney, formatMoneyCompact, formatPercent, type AppLocale, type Currency } from "@/lib/money";
import { formatDate, nextDayOfMonth } from "@/lib/format/date";
import { Card, ErrorNote, PageTitle, SectionTitle } from "@/components/ui/Card";
import { Meter } from "@/components/ui/Meter";
import { ChevronRightIcon } from "@/components/icons";
import { InstallmentRow } from "./InstallmentRow";
import { RatioCard } from "./RatioCard";
import { AddAccount } from "./AddAccount";

export type AccountsTab = "assets" | "debts";

/** Halaman Akun & Utang (TD §11): tab Aset/Utang, rasio cicilan, limit, cicilan. */
export async function AccountsView({ locale, tab }: { locale: AppLocale; tab: AccountsTab }) {
  const t = await getTranslations("Accounts");
  let accounts: Account[], nw: NetWorth, debts: Debts, canEdit: boolean;
  try {
    [{ accounts }, nw, debts, canEdit] = await Promise.all([
      unwrap(api().GET("/v1/accounts", { params: { query: { type: "asset" } } })),
      unwrap(api().GET("/v1/reports/net-worth", { params: { query: { months: 1 } } })),
      unwrap(api().GET("/v1/debts")),
      getSession().then(Boolean), // demo (tanpa sesi) hanya-baca: tanpa tombol ubah
    ]);
  } catch {
    return <ErrorNote>{t("loadError")}</ErrorNote>;
  }

  const tabs: { key: AccountsTab; label: string }[] = [
    { key: "assets", label: t("tabAssets", { total: formatMoneyCompact(nw.assets, locale) }) },
    { key: "debts", label: t("tabDebts", { total: formatMoneyCompact(debts.total, locale) }) },
  ];
  return (
    <>
      <PageTitle>{t("title")}</PageTitle>
      <nav aria-label={t("tabsLabel")} className="grid grid-cols-2 gap-1 rounded-sm bg-line/70 p-1">
        {tabs.map(({ key, label }) => (
          <Link key={key} href={key === "assets" ? "/accounts" : "/accounts?tab=debts"} aria-current={tab === key ? "page" : undefined}
            className={`tabular flex min-h-11 items-center justify-center rounded-input px-2 text-center text-sm font-bold ${tab === key ? "bg-surface text-text shadow-sm" : "text-muted"}`}>
            {label}
          </Link>
        ))}
      </nav>
      {tab === "assets" ? <AssetList accounts={accounts} locale={locale} /> : <DebtList debts={debts} locale={locale} />}
      {canEdit && <AddAccount key={tab} defaultKind={tab === "assets" ? "asset" : "liability"} />}
    </>
  );
}

async function AssetList({ accounts, locale }: { accounts: Account[]; locale: AppLocale }) {
  const t = await getTranslations("Accounts");
  const ts = await getTranslations("Subtype");
  const subtype = (s: string) => (ts.has(s) ? ts(s) : ts("other"));
  if (accounts.length === 0) return <Card><p className="text-sm text-muted">{t("emptyAssets")}</p></Card>;
  return (
    <>
      <ul className="divide-y divide-line overflow-hidden rounded-card bg-surface">
        {accounts.map((a) => (
          <li key={a.id}>
            <Link href={`/accounts/${a.id}`} className="flex min-h-16 items-center gap-3 px-5 py-3.5 hover:bg-bg/60">
              <div className="flex min-w-0 flex-1 flex-col">
                <span className="truncate font-semibold">{a.name}</span>
                <span className="text-xs text-muted">
                  {subtype(a.subtype)}
                  {a.on_budget && <> · {t("onBudget")}</>}
                </span>
              </div>
              <span className="tabular shrink-0 font-bold">{formatMoney(a.balance, a.currency as Currency, locale)}</span>
              <ChevronRightIcon width={18} height={18} className="shrink-0 text-muted" />
            </Link>
          </li>
        ))}
      </ul>
      <p className="px-1 text-xs leading-relaxed text-muted">{t("assetsNote")}</p>
    </>
  );
}

async function DebtList({ debts, locale }: { debts: Debts; locale: AppLocale }) {
  const t = await getTranslations("Credit");
  const td = await getTranslations("Debts");
  const ts = await getTranslations("Subtype");
  const money = (a: string) => formatMoney(a, "IDR", locale);
  const today = new Date().toISOString().slice(0, 10);
  if (debts.accounts.length === 0) return <Card><p className="text-sm text-muted">{td("empty")}</p></Card>;
  return (
    <>
      <RatioCard debts={debts} locale={locale} />
      <SectionTitle className="sr-only">{td("installmentsTitle")}</SectionTitle>
      <ul className="flex flex-col gap-3">
        {debts.accounts.map(({ account: a, installments }) => (
          <li key={a.id}>
            <Card className="flex flex-col gap-3">
              <Link href={`/accounts/${a.id}`} className="-m-1 flex items-start justify-between gap-3 rounded-input p-1 hover:bg-bg/60">
                <div className="flex min-w-0 flex-col">
                  <span className="font-bold">{a.name}</span>
                  <span className="text-xs text-muted">{ts.has(a.subtype) ? ts(a.subtype) : ts("other")}</span>
                </div>
                <span className="tabular shrink-0 font-extrabold">{money(a.balance)}</span>
              </Link>
              {a.credit?.utilization && (
                <div className="flex flex-col gap-1.5">
                  <Meter fraction={a.credit.utilization} label={t("used", { pct: formatPercent(a.credit.utilization, locale), limit: money(a.credit.limit) })} />
                  <div className="flex justify-between gap-3 text-xs text-muted">
                    <span>{t("usedShort", { pct: formatPercent(a.credit.utilization, locale) })}</span>
                    <span className="tabular">{t("availableLimit", { amount: money(a.credit.available) })}</span>
                  </div>
                </div>
              )}
              {a.credit?.due_day && (
                <p className="text-xs font-bold text-warn-fg">
                  {t("nextDue", { date: formatDate(nextDayOfMonth(a.credit.due_day, today), locale, { day: "numeric", month: "short" }) })}
                </p>
              )}
              {installments.length > 0 && (
                <ul className="flex flex-col divide-y divide-line border-t border-line pt-3">
                  {installments.map((i) => <InstallmentRow key={i.id} item={i} locale={locale} />)}
                </ul>
              )}
            </Card>
          </li>
        ))}
      </ul>
    </>
  );
}

export function AccountsSkeleton() {
  return (
    <div aria-hidden className="flex animate-pulse flex-col gap-5">
      <div className="h-9 w-32 rounded-lg bg-line" />
      <div className="h-13 rounded-sm bg-line" />
      <div className="h-80 rounded-card bg-surface" />
    </div>
  );
}
