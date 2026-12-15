import { getTranslations } from "next-intl/server";
import type { Cashflow, MarketSnapshot, NetWorth, NewsItem } from "@kira/api-client";
import { Link } from "@/i18n/navigation";
import { api, unwrap } from "@/lib/api/server";
import { getSession } from "@/lib/auth/session";
import { formatDecimal, formatMoney, formatMoneyCompact, formatPercent, abs, isNegative, type AppLocale } from "@/lib/money";
import { formatDate, formatMonthLong } from "@/lib/format/date";
import { Card, ErrorNote, PageTitle, SectionTitle } from "@/components/ui/Card";
import { DataTable } from "@/components/ui/DataTable";
import { NetWorthChart } from "@/components/charts/NetWorthChart";
import { CashflowSankey } from "@/components/charts/CashflowSankey";
import { ChevronRightIcon } from "@/components/icons";
import { MarketCard, NewsCard } from "./MarketCards";

/** Beranda: kekayaan bersih + tren 12 bulan + ke mana gaji bulan lalu. */
export async function HomeView({ locale }: { locale: AppLocale }) {
  const t = await getTranslations("Home");
  let nw: NetWorth, cf: Cashflow, market: MarketSnapshot | null, news: NewsItem[] | null;
  // Nama depan user beta; pengunjung tanpa sesi melihat persona demo.
  const firstName = (await getSession())?.user.name.trim().split(/\s+/)[0] || t("name");
  try {
    // Data pasar & berita bersifat pelengkap: kalau gagal, Beranda tetap tampil tanpa kartunya.
    [nw, cf, market, news] = await Promise.all([
      unwrap(api().GET("/v1/reports/net-worth")),
      unwrap(api().GET("/v1/reports/cashflow")),
      unwrap(api().GET("/v1/market")).catch(() => null),
      unwrap(api().GET("/v1/news", { params: { query: { limit: 5 } } })).then((r) => r.items).catch(() => null),
    ]);
  } catch {
    return <ErrorNote>{t("loadError")}</ErrorNote>;
  }
  const money = (a: string) => formatMoney(a, "IDR", locale);
  const usd = nw.rates.find((r) => r.base === "USD");

  return (
    <>
      <div>
        <p className="text-sm text-muted">{t("greeting")}</p>
        <PageTitle>{firstName}</PageTitle>
      </div>

      <section aria-labelledby="nw-title" className="flex flex-col gap-5 rounded-hero bg-hero p-6 text-white">
        <div className="flex flex-col gap-1">
          <h2 id="nw-title" className="text-sm font-medium text-white/80">{t("netWorth")}</h2>
          <p className="tabular text-4xl font-extrabold tracking-tight">{money(nw.net_worth)}</p>
        </div>
        <dl className="grid grid-cols-3 gap-3 border-t border-white/15 pt-4">
          {[[t("assets"), nw.assets], [t("debts"), nw.liabilities], [t("liquid"), nw.liquid]].map(([label, value]) => (
            <div key={label} className="flex min-w-0 flex-col gap-0.5">
              <dt className="text-xs text-white/75">{label}</dt>
              <dd className="tabular truncate text-base font-bold sm:text-lg">
                <span className="sm:hidden">{formatMoneyCompact(value, locale)}</span>
                <span className="hidden sm:inline">{money(value)}</span>
              </dd>
            </div>
          ))}
        </dl>
        {usd && (
          <p className="text-xs text-white/70">
            {t("rateNote", { rate: formatDecimal(usd.rate, locale), date: formatDate(usd.rate_date, locale) })}
          </p>
        )}
      </section>

      {market && <MarketCard market={market} locale={locale} />}
      <NetWorthCard points={nw.points} locale={locale} />
      <CashflowCard cf={cf} locale={locale} />
      {news && <NewsCard items={news} locale={locale} />}

      <Link href="/transactions" className="flex min-h-12 items-center justify-between rounded-card bg-surface px-5 font-bold text-primary">
        {t("seeTransactions")}
        <ChevronRightIcon width={20} height={20} />
      </Link>
      <Link href="/accounts" className="flex min-h-12 items-center justify-between rounded-card bg-surface px-5 font-bold text-primary">
        {t("seeAccounts")}
        <ChevronRightIcon width={20} height={20} />
      </Link>
      <p className="text-center text-xs text-muted">
        {t("disclaimer")}{" "}
        <Link href="/about" className="font-bold text-primary underline">{t("aboutLink")}</Link>
      </p>
    </>
  );
}

async function NetWorthCard({ points, locale }: { points: NetWorth["points"]; locale: AppLocale }) {
  const t = await getTranslations("Home");
  const tc = await getTranslations("Charts");
  if (points.length < 2) return null;
  const first = points[0];
  const last = points[points.length - 1];
  const money = (a: string) => formatMoney(a, "IDR", locale);
  return (
    <Card aria-labelledby="nw-chart-title" className="flex flex-col gap-3">
      <SectionTitle id="nw-chart-title">{t("chartTitle")}</SectionTitle>
      <NetWorthChart points={points} locale={locale} todayLabel={tc("today")}
        ariaLabel={tc("netWorthAria", { from: money(first.net_worth), fromDate: formatDate(first.date, locale), to: money(last.net_worth), toDate: formatDate(last.date, locale) })} />
      <DataTable summary={tc("viewTable")} caption={t("chartTitle")} head={[tc("month"), tc("netWorth"), tc("assets"), tc("debts")]}
        rows={points.map((p) => [formatDate(p.date, locale), money(p.net_worth), money(p.assets), money(p.liabilities)])} />
    </Card>
  );
}

async function CashflowCard({ cf, locale }: { cf: Cashflow; locale: AppLocale }) {
  const t = await getTranslations("Home");
  const tf = await getTranslations("Cashflow");
  const tc = await getTranslations("Charts");
  const money = (a: string) => formatMoney(a, "IDR", locale);
  const month = formatMonthLong(cf.month, locale);
  const label = (n: Cashflow["nodes"][number]) =>
    n.label ?? (n.kind === "hub" ? tf("hub") : n.kind === "saved" ? tf("saved") : tf("deficit"));
  const amount = (id: string) => {
    if (id === "hub") return cf.income;
    if (id === "saved") return cf.saved;
    if (id === "deficit") return abs(cf.saved);
    return cf.links.find((l) => l.source === id || l.target === id)?.value ?? "0";
  };
  const nodes = cf.nodes.map((n) => ({ ...n, label: label(n), amount: amount(n.id) }));
  const name = new Map(nodes.map((n) => [n.id, n.label]));

  return (
    <Card aria-labelledby="cf-title" className="flex flex-col gap-3">
      <div className="flex flex-col gap-1">
        <SectionTitle id="cf-title">{t("cashflowTitle", { month })}</SectionTitle>
        <p className="text-sm text-muted">{tf("summary", { income: money(cf.income), expense: money(cf.expense) })}</p>
        {cf.saved_rate && !isNegative(cf.saved) && (
          <p className="text-sm font-semibold text-ok-fg">{tf("savedSummary", { saved: money(cf.saved), pct: formatPercent(cf.saved_rate, locale) })}</p>
        )}
        {isNegative(cf.saved) && <p className="text-sm font-semibold text-danger">{tf("deficitSummary", { deficit: money(abs(cf.saved)) })}</p>}
      </div>
      {cf.links.length === 0 ? (
        <p className="text-sm text-muted">{tf("empty")}</p>
      ) : (
        <>
          <CashflowSankey nodes={nodes} links={cf.links} locale={locale}
            ariaLabel={tf("aria", { month, income: money(cf.income), expense: money(cf.expense) })} />
          <DataTable summary={tc("viewTable")} caption={t("cashflowTitle", { month })} head={[tc("from"), tc("to"), tc("amount")]}
            rows={cf.links.map((l) => [name.get(l.source) ?? l.source, name.get(l.target) ?? l.target, money(l.value)])} />
        </>
      )}
    </Card>
  );
}

export function HomeSkeleton() {
  return (
    <div aria-hidden className="flex animate-pulse flex-col gap-5">
      <div className="h-12 w-40 rounded-lg bg-line" />
      <div className="h-48 rounded-hero bg-hero/80" />
      <div className="h-64 rounded-card bg-surface" />
      <div className="h-72 rounded-card bg-surface" />
    </div>
  );
}
