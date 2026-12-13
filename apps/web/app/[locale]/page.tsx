import { Suspense } from "react";
import Image from "next/image";
import { getLocale, getTranslations } from "next-intl/server";
import type { Account } from "@kira/api-client";
import { Link } from "@/i18n/navigation";
import type { Locale } from "@/i18n/routing";
import { api, unwrap } from "@/lib/api/server";
import { formatDecimal, formatMoney, type Currency } from "@/lib/money";

// Minggu 1: Beranda sederhana yang membaca akun Raka dari Go API.
export default async function HomePage() {
  const t = await getTranslations("Header");
  const locale = (await getLocale()) as Locale;
  const other: Locale = locale === "id" ? "en" : "id";

  return (
    <div className="mx-auto flex max-w-3xl flex-col gap-6 px-4 py-6 sm:px-6 sm:py-10">
      <header className="flex flex-wrap items-center justify-between gap-3">
        <div className="flex items-center gap-3">
          <Image src="/kira-wordmark.svg" alt="Kira" width={58} height={30} priority />
          <span className="text-sm font-semibold text-muted">{t("tagline")}</span>
        </div>
        <div className="flex items-center gap-2">
          <span className="rounded-[10px] bg-warn-bg px-2.5 py-1.5 text-xs font-bold text-warn-fg">{t("demo")}</span>
          <Link
            href="/"
            locale={other}
            aria-label={t("switchLanguageLabel")}
            className="flex min-h-11 items-center rounded-full border border-line bg-surface px-4 text-sm font-bold text-text hover:border-primary"
          >
            {t("switchLanguage")}
          </Link>
        </div>
      </header>

      <Suspense fallback={<HomeSkeleton />}>
        <Accounts locale={locale} />
      </Suspense>
    </div>
  );
}

async function Accounts({ locale }: { locale: Locale }) {
  const t = await getTranslations("Home");
  const ts = await getTranslations("Subtype");

  let accounts: Account[];
  let netWorth;
  try {
    [{ accounts }, netWorth] = await Promise.all([
      unwrap(api().GET("/v1/accounts")),
      unwrap(api().GET("/v1/reports/net-worth")),
    ]);
  } catch {
    return (
      <p role="alert" className="rounded-card bg-surface p-5 text-sm text-danger">
        {t("loadError")}
      </p>
    );
  }

  const money = (a: string, c: Currency = "IDR") => formatMoney(a, c, locale);
  const assets = accounts.filter((a) => a.type === "asset");
  const debts = accounts.filter((a) => a.type === "liability");
  const usd = netWorth.rates.find((r) => r.base === "USD");
  const subtype = (s: string) => (ts.has(s) ? ts(s) : ts("other"));

  return (
    <>
      <div>
        <p className="text-sm text-muted">{t("greeting")}</p>
        <h1 className="text-2xl font-extrabold">{t("name")}</h1>
      </div>

      <section aria-labelledby="nw-title" className="flex flex-col gap-5 rounded-hero bg-hero p-6 text-white">
        <div className="flex flex-col gap-1">
          <h2 id="nw-title" className="text-sm font-medium text-white/80">
            {t("netWorth")}
          </h2>
          <p className="tabular text-4xl font-extrabold tracking-tight">{money(netWorth.net_worth)}</p>
        </div>
        <dl className="grid grid-cols-3 gap-3 border-t border-white/15 pt-4">
          {[
            [t("assets"), netWorth.assets],
            [t("debts"), netWorth.liabilities],
            [t("liquid"), netWorth.liquid],
          ].map(([label, value]) => (
            <div key={label} className="flex flex-col gap-0.5">
              <dt className="text-xs text-white/75">{label}</dt>
              <dd className="tabular text-base font-bold sm:text-lg">{money(value)}</dd>
            </div>
          ))}
        </dl>
        {usd && (
          <p className="text-xs text-white/70">
            {t("rateNote", {
              rate: formatDecimal(usd.rate, locale),
              date: new Intl.DateTimeFormat(locale === "id" ? "id-ID" : "en-US", { dateStyle: "medium", timeZone: "UTC" }).format(
                new Date(usd.rate_date),
              ),
            })}
          </p>
        )}
      </section>

      <AccountGroup title={t("assetsTitle")} accounts={assets} render={(a) => (
        <>
          <span className="text-xs text-muted">
            {subtype(a.subtype)}
            {a.on_budget && <> · {t("onBudget")}</>}
          </span>
          <span className="tabular font-bold">{money(a.balance, a.currency)}</span>
        </>
      )} />

      <AccountGroup title={t("debtsTitle")} accounts={debts} render={(a) => (
        <>
          <span className="text-xs text-muted">
            {subtype(a.subtype)}
            {a.credit && <> · {t("available", { available: money(a.credit.available), limit: money(a.credit.limit) })}</>}
          </span>
          <span className="tabular font-bold">{money(a.balance, a.currency)}</span>
        </>
      )} />

      <p className="text-center text-xs text-muted">{t("disclaimer")}</p>
    </>
  );
}

function AccountGroup({ title, accounts, render }: { title: string; accounts: Account[]; render: (a: Account) => React.ReactNode }) {
  return (
    <section className="flex flex-col gap-2">
      <h2 className="text-lg font-extrabold">{title}</h2>
      <ul className="divide-y divide-line overflow-hidden rounded-card bg-surface">
        {accounts.map((a) => (
          <li key={a.id} className="flex flex-wrap items-baseline justify-between gap-x-4 gap-y-1 px-5 py-4">
            <span className="w-full font-semibold">{a.name}</span>
            {render(a)}
          </li>
        ))}
      </ul>
    </section>
  );
}

function HomeSkeleton() {
  return (
    <div aria-hidden className="flex animate-pulse flex-col gap-6">
      <div className="h-12 w-40 rounded-lg bg-line" />
      <div className="h-48 rounded-hero bg-hero/80" />
      <div className="h-64 rounded-card bg-surface" />
    </div>
  );
}
