import { getTranslations } from "next-intl/server";
import type { AccountDetail, EntryPage } from "@kira/api-client";
import { Link } from "@/i18n/navigation";
import { api, ApiError, unwrap } from "@/lib/api/server";
import { getSession } from "@/lib/auth/session";
import { formatMoney, formatPercent, formatRate, type AppLocale, type Currency } from "@/lib/money";
import { formatDate, nextDayOfMonth } from "@/lib/format/date";
import { Card, ErrorNote, PageTitle } from "@/components/ui/Card";
import { Meter } from "@/components/ui/Meter";
import { ChevronLeftIcon } from "@/components/icons";
import { EntryList } from "./EntryList";
import { InstallmentRow } from "./InstallmentRow";
import { AccountActions } from "./AccountActions";

/** Detail akun (TD §11): kartu kredit → tagihan, limit, tanggal & cicilan; akun lain → saldo. Lalu riwayat. */
export async function AccountDetailView({ id, cursor, locale }: { id: string; cursor?: string; locale: AppLocale }) {
  const t = await getTranslations("Accounts");
  const tc = await getTranslations("Credit");
  const ts = await getTranslations("Subtype");
  let detail: AccountDetail, page: EntryPage, canEdit: boolean;
  try {
    [detail, page, canEdit] = await Promise.all([
      unwrap(api().GET("/v1/accounts/{id}", { params: { path: { id } } })),
      unwrap(api().GET("/v1/entries", { params: { query: { account_id: id, cursor, limit: 25 } } })),
      getSession().then(Boolean),
    ]);
  } catch (err) {
    const missing = err instanceof ApiError && (err.status === 404 || err.status === 400);
    return (
      <>
        <BackLink label={t("back")} />
        <ErrorNote>{missing ? t("notFound") : t("loadError")}</ErrorNote>
      </>
    );
  }
  const a = detail.account;
  const money = (v: string) => formatMoney(v, a.currency as Currency, locale);
  const today = new Date().toISOString().slice(0, 10);

  return (
    <>
      <div className="flex flex-col gap-2">
        <BackLink label={t("back")} />
        <PageTitle>{a.name}</PageTitle>
        <p className="-mt-1 text-sm text-muted">{ts.has(a.subtype) ? ts(a.subtype) : ts("other")}</p>
      </div>

      <section aria-label={a.credit ? tc("currentBill") : t("balance")} className="flex flex-col gap-4 rounded-hero bg-hero p-6 text-white">
        <div className="flex flex-col gap-1">
          <p className="text-sm text-white/80">{a.credit ? tc("currentBill") : t("balance")}</p>
          <p className="tabular text-4xl font-extrabold tracking-tight">{money(a.balance)}</p>
        </div>
        {a.credit?.utilization && (
          <div className="flex flex-col gap-2">
            <Meter tone="mint" onDark fraction={a.credit.utilization}
              label={tc("used", { pct: formatPercent(a.credit.utilization, locale), limit: money(a.credit.limit) })} />
            <div className="flex flex-wrap justify-between gap-x-3 text-sm">
              <span>{tc("used", { pct: formatPercent(a.credit.utilization, locale), limit: money(a.credit.limit) })}</span>
              <span className="tabular">{tc("remaining", { amount: money(a.credit.available) })}</span>
            </div>
          </div>
        )}
        {a.credit && (
          <dl className="grid grid-cols-3 gap-3 border-t border-white/15 pt-4">
            {a.credit.statement_day && (
              <div>
                <dt className="text-xs text-white/75">{tc("statementDay")}</dt>
                <dd className="font-bold">{tc("dayOfMonth", { day: a.credit.statement_day })}</dd>
              </div>
            )}
            {a.credit.due_day && (
              <div>
                <dt className="text-xs text-white/75">{tc("dueDate")}</dt>
                <dd className="font-bold">{formatDate(nextDayOfMonth(a.credit.due_day, today), locale, { day: "numeric", month: "short" })}</dd>
              </div>
            )}
            {a.credit.monthly_rate && (
              <div>
                <dt className="text-xs text-white/75">{tc("interest")}</dt>
                <dd className="font-bold">{tc("interestValue", { rate: formatRate(a.credit.monthly_rate, locale) })}</dd>
              </div>
            )}
          </dl>
        )}
      </section>

      {detail.installments.length > 0 && (
        <Card aria-labelledby="inst-title" className="flex flex-col gap-3">
          <h2 id="inst-title" className="font-extrabold">{tc("installmentsOnAccount")}</h2>
          <ul className="flex flex-col divide-y divide-line">
            {detail.installments.map((i) => <InstallmentRow key={i.id} item={i} locale={locale} />)}
          </ul>
        </Card>
      )}

      <EntryList entries={page.entries} accountId={a.id} locale={locale} nextCursor={page.next_cursor} isFirstPage={!cursor} />

      {canEdit && <AccountActions key={a.name} id={a.id} name={a.name} isZero={/^-?0(\.0+)?$/.test(a.balance)} />}
    </>
  );
}

function BackLink({ label }: { label: string }) {
  return (
    <Link href="/accounts" className="-ml-2 flex min-h-11 w-fit items-center gap-1 rounded-full px-2 text-sm font-bold text-primary">
      <ChevronLeftIcon width={18} height={18} />
      {label}
    </Link>
  );
}

export function AccountDetailSkeleton() {
  return (
    <div aria-hidden className="flex animate-pulse flex-col gap-5">
      <div className="h-16 w-56 rounded-lg bg-line" />
      <div className="h-44 rounded-hero bg-hero/80" />
      <div className="h-72 rounded-card bg-surface" />
    </div>
  );
}
