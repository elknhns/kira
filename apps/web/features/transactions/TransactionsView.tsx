import { getTranslations } from "next-intl/server";
import type { Account, Category, Entry, EntryPage } from "@kira/api-client";
import { Link } from "@/i18n/navigation";
import { api, unwrap } from "@/lib/api/server";
import { getSession } from "@/lib/auth/session";
import { abs, formatMoney, isNegative, type AppLocale, type Currency } from "@/lib/money";
import { formatDate } from "@/lib/format/date";
import { ErrorNote, PageTitle } from "@/components/ui/Card";
import { ReverseButton } from "./ReverseButton";

export type TxnFilter = { account?: string; from?: string; to?: string; cursor?: string };

const UUID = /^[0-9a-f-]{36}$/i;
const DATE = /^\d{4}-\d{2}-\d{2}$/;
const field = "min-h-11 rounded-input border border-line bg-bg px-3 text-base font-normal text-text md:text-sm";

/** Bersihkan query string sebelum dikirim ke API (isian buruk = diabaikan, bukan error). */
export function cleanFilter(q: Record<string, string | string[] | undefined>): TxnFilter {
  const s = (k: string) => (typeof q[k] === "string" ? (q[k] as string) : undefined);
  return {
    account: UUID.test(s("account") ?? "") ? s("account") : undefined,
    from: DATE.test(s("from") ?? "") ? s("from") : undefined,
    to: DATE.test(s("to") ?? "") ? s("to") : undefined,
    cursor: s("cursor"),
  };
}

/** Semua transaksi, terbaru dulu, dengan filter akun/kategori & rentang tanggal, plus koreksi. */
export async function TransactionsView({ filter, locale }: { filter: TxnFilter; locale: AppLocale }) {
  const t = await getTranslations("Txn");
  let page: EntryPage, accounts: Account[], categories: Category[], canEdit: boolean;
  try {
    [page, { accounts }, { categories }, canEdit] = await Promise.all([
      unwrap(api().GET("/v1/entries", { params: { query: { account_id: filter.account, from: filter.from, to: filter.to, cursor: filter.cursor, limit: 30 } } })),
      unwrap(api().GET("/v1/accounts")),
      unwrap(api().GET("/v1/categories")),
      getSession().then(Boolean),
    ]);
  } catch {
    return <ErrorNote>{t("loadError")}</ErrorNote>;
  }
  const groups = new Map<string, Entry[]>();
  for (const e of page.entries) groups.set(e.date, [...(groups.get(e.date) ?? []), e]);
  const base = new URLSearchParams(Object.entries({ account: filter.account, from: filter.from, to: filter.to }).filter((kv): kv is [string, string] => Boolean(kv[1])));
  const more = page.next_cursor ? `/transactions?${new URLSearchParams([...base, ["cursor", page.next_cursor]])}` : null;
  const filtered = base.size > 0;

  return (
    <>
      <div className="flex items-center justify-between gap-3">
        <PageTitle>{t("title")}</PageTitle>
        <div className="flex items-center gap-2">
          <Link href="/transactions/import" className="flex min-h-11 items-center rounded-full border border-primary px-4 text-sm font-bold text-primary">{t("import")}</Link>
          <Link href="/transactions/new" className="flex min-h-11 items-center rounded-full bg-primary px-4 text-sm font-bold text-on-primary">{t("new")}</Link>
        </div>
      </div>

      <form method="get" className="grid grid-cols-2 gap-3 rounded-card bg-surface p-4 sm:grid-cols-[2fr_1fr_1fr_auto] sm:items-end">
        <label className="col-span-2 flex flex-col gap-1.5 text-sm font-semibold sm:col-span-1">
          {t("filterAccount")}
          <select name="account" defaultValue={filter.account ?? ""} className={field}>
            <option value="">{t("all")}</option>
            <optgroup label={t("accounts")}>{accounts.map((a) => <option key={a.id} value={a.id}>{a.name}</option>)}</optgroup>
            <optgroup label={t("categories")}>{categories.map((c) => <option key={c.id} value={c.id}>{c.name}</option>)}</optgroup>
          </select>
        </label>
        <label className="flex flex-col gap-1.5 text-sm font-semibold">
          {t("from")}
          <input type="date" name="from" defaultValue={filter.from} className={field} />
        </label>
        <label className="flex flex-col gap-1.5 text-sm font-semibold">
          {t("to")}
          <input type="date" name="to" defaultValue={filter.to} className={field} />
        </label>
        <div className="col-span-2 flex gap-2 sm:col-span-1">
          <button type="submit" className="min-h-11 flex-1 rounded-full border border-primary px-4 text-sm font-bold text-primary">{t("apply")}</button>
          {filtered && <Link href="/transactions" className="flex min-h-11 items-center px-2 text-sm font-bold text-muted">{t("reset")}</Link>}
        </div>
      </form>

      {page.entries.length === 0 && <p className="rounded-card bg-surface p-5 text-sm text-muted">{t(filtered ? "emptyFiltered" : "empty")}</p>}
      {[...groups].map(([date, items]) => (
        <section key={date} className="flex flex-col gap-1.5">
          <h2 className="px-1 text-xs font-bold text-muted">{formatDate(date, locale, { weekday: "short", day: "numeric", month: "long", year: "numeric" })}</h2>
          <ul className="divide-y divide-line overflow-hidden rounded-card bg-surface">
            {items.map((e) => <Row key={e.id} entry={e} focus={filter.account} locale={locale} canEdit={canEdit} />)}
          </ul>
        </section>
      ))}
      <div className="flex gap-2">
        {more && <Link href={more} scroll={false} className="flex min-h-11 items-center rounded-full border border-primary px-4 text-sm font-bold text-primary">{t("loadMore")}</Link>}
        {filter.cursor && <Link href={`/transactions${base.size ? `?${base}` : ""}`} className="flex min-h-11 items-center px-4 text-sm font-bold text-primary">{t("newest")}</Link>}
      </div>
      <p className="px-1 text-xs leading-relaxed text-muted">{t("immutable")}</p>
    </>
  );
}

/**
 * Nominal yang ditampilkan diambil dari satu posting, tanpa hitungan: posting akun yang difilter,
 * kalau tidak ada filter → posting aset untuk jurnal pecahan, posting kategori (dibalik tandanya)
 * untuk jurnal biasa, selain itu posting akun asal.
 */
async function Row({ entry: e, focus, locale, canEdit }: { entry: Entry; focus?: string; locale: AppLocale; canEdit: boolean }) {
  const t = await getTranslations("Txn");
  const te = await getTranslations("Entries");
  const category = e.postings.find((p) => p.account_type === "expense" || p.account_type === "income");
  // Dari sisi user, nominal = kebalikan posting kategori: belanja (beban +) tampil −, gaji (pendapatan −) tampil +,
  // dan jurnal baliknya otomatis bertanda sebaliknya. Hanya membalik tanda string, tanpa aritmetika.
  // Jurnal pecahan (cicilan = pokok + bunga, gaji = bersih + pajak): satu posting kategori hanya
  // sebagian, jadi pakai posting akun aset/utang = uang yang benar-benar keluar/masuk rekening.
  const split = category && e.postings.length > 2
    ? (e.postings.find((p) => p.account_type === "asset") ?? e.postings.find((p) => p.account_type === "liability"))
    : undefined;
  const picked =
    e.postings.find((p) => p.account_id === focus) ??
    split ??
    (category ? { ...category, amount: isNegative(category.amount) ? abs(category.amount) : `-${category.amount}` } : e.postings.find((p) => isNegative(p.amount)));
  if (!picked) return null;
  const transfer = !category;
  const out = isNegative(picked.amount);
  const reversed = Boolean(e.reversed_by);
  const names = e.postings.filter((p) => p.account_type !== "equity" && p.account_id !== focus).map((p) => p.account_name);
  const badge = e.kind === "reversal" ? te("reversal") : reversed ? te("reversed") : e.kind === "opening" ? te("opening") : e.kind === "valuation" ? te("valuation") : transfer ? t("type.transfer") : null;
  const reversible = canEdit && !reversed && (e.kind === "normal" || e.kind === "fx_conversion");

  return (
    <li className="flex items-center justify-between gap-3 px-4 py-3">
      <div className="flex min-w-0 flex-col">
        <span className={`truncate font-semibold ${reversed ? "text-muted line-through" : ""}`}>{e.description}</span>
        <span className="flex flex-wrap items-center gap-x-2 gap-y-0.5 text-xs text-muted">
          {badge && <span className={`rounded-full px-2 py-0.5 font-bold ${e.kind === "reversal" || reversed ? "bg-warn-bg text-warn-fg" : "bg-bg"}`}>{badge}</span>}
          <span className="truncate">{names.join(" · ")}</span>
        </span>
      </div>
      <div className="flex shrink-0 flex-col items-end">
        <span className={`tabular font-bold ${reversed ? "text-muted line-through" : transfer || out ? "" : "text-ok-fg"}`}>
          {transfer && !focus ? "" : out ? "−" : "+"}
          {formatMoney(abs(picked.amount), picked.currency as Currency, locale)}
        </span>
        {reversible && <ReverseButton id={e.id} />}
      </div>
    </li>
  );
}

export function TransactionsSkeleton() {
  return (
    <div aria-hidden className="flex animate-pulse flex-col gap-5">
      <div className="h-9 w-40 rounded-lg bg-line" />
      <div className="h-24 rounded-card bg-surface" />
      <div className="h-80 rounded-card bg-surface" />
    </div>
  );
}
