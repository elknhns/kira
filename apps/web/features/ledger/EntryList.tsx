import { getTranslations } from "next-intl/server";
import type { Entry } from "@kira/api-client";
import { Link } from "@/i18n/navigation";
import { abs, formatMoney, isNegative, type AppLocale, type Currency } from "@/lib/money";
import { formatDate } from "@/lib/format/date";

/**
 * Riwayat transaksi satu akun, dikelompokkan per tanggal. Nominal ditampilkan dari sudut pandang
 * pemilik: uang keluar (atau belanja pakai kartu kredit) bertanda minus. Itu sama dengan tanda
 * posting mentah, jadi tidak ada hitungan di sini.
 */
export async function EntryList({ entries, accountId, locale, nextCursor, isFirstPage }: {
  entries: Entry[];
  accountId: string;
  locale: AppLocale;
  nextCursor?: string;
  isFirstPage: boolean;
}) {
  const t = await getTranslations("Entries");
  const groups = new Map<string, Entry[]>();
  for (const e of entries) groups.set(e.date, [...(groups.get(e.date) ?? []), e]);

  return (
    <section aria-labelledby="history-title" className="flex flex-col gap-3">
      <h2 id="history-title" className="text-lg font-extrabold">{t("history")}</h2>
      {entries.length === 0 && <p className="text-sm text-muted">{t("noEntries")}</p>}
      {[...groups].map(([date, items]) => (
        <div key={date} className="flex flex-col gap-1.5">
          <h3 className="px-1 text-xs font-bold text-muted">{formatDate(date, locale, { weekday: "short", day: "numeric", month: "long", year: "numeric" })}</h3>
          <ul className="divide-y divide-line overflow-hidden rounded-card bg-surface">
            {items.map((e) => <EntryRow key={e.id} entry={e} accountId={accountId} locale={locale} />)}
          </ul>
        </div>
      ))}
      <div className="flex flex-wrap gap-2">
        {nextCursor && (
          <Link href={`/accounts/${accountId}?cursor=${encodeURIComponent(nextCursor)}`} scroll={false}
            className="flex min-h-11 items-center rounded-full border border-primary px-4 text-sm font-bold text-primary">
            {t("loadMore")}
          </Link>
        )}
        {!isFirstPage && (
          <Link href={`/accounts/${accountId}`} className="flex min-h-11 items-center rounded-full px-4 text-sm font-bold text-primary">
            {t("newest")}
          </Link>
        )}
      </div>
      <p className="px-1 text-xs leading-relaxed text-muted">{t("immutableNote")}</p>
    </section>
  );
}

async function EntryRow({ entry: e, accountId, locale }: { entry: Entry; accountId: string; locale: AppLocale }) {
  const t = await getTranslations("Entries");
  const mine = e.postings.find((p) => p.account_id === accountId);
  if (!mine) return null;
  const others = e.postings.filter((p) => p.account_id !== accountId).map((p) => p.account_name);
  const out = isNegative(mine.amount);
  const shown = formatMoney(abs(mine.amount), mine.currency as Currency, locale);
  const reversed = Boolean(e.reversed_by);
  const badge =
    e.kind === "reversal" ? t("reversal") : reversed ? t("reversed") : e.kind === "opening" ? t("opening") : e.kind === "valuation" ? t("valuation") : null;

  return (
    <li className="flex items-center justify-between gap-4 px-4 py-3">
      <div className="flex min-w-0 flex-col">
        <span className={`truncate font-semibold ${reversed ? "text-muted line-through" : ""}`}>{e.description}</span>
        <span className="flex flex-wrap items-center gap-x-2 gap-y-0.5 text-xs text-muted">
          {badge && (
            <span className={`rounded-full px-2 py-0.5 font-bold ${e.kind === "reversal" || reversed ? "bg-warn-bg text-warn-fg" : "bg-bg"}`}>{badge}</span>
          )}
          <span className="truncate">{others.join(", ")}</span>
        </span>
      </div>
      <span className={`tabular shrink-0 font-bold ${reversed ? "text-muted line-through" : out ? "" : "text-ok-fg"}`}>
        {out ? "−" : "+"}
        {shown}
      </span>
    </li>
  );
}
