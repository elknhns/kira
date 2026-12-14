import { getTranslations } from "next-intl/server";
import type { MarketSnapshot, NewsItem } from "@kira/api-client";
import { formatDate, formatInstantDate } from "@/lib/format/date";
import { formatDecimal, formatRate, type AppLocale } from "@/lib/money";
import { Card, SectionTitle } from "@/components/ui/Card";

/** Ticker kurs USD/IDR (ECB) + BI-Rate, masing-masing dengan tanggal datanya (PLAN §3.8). */
export async function MarketCard({ market, locale }: { market: MarketSnapshot; locale: AppLocale }) {
  const t = await getTranslations("Market");
  const { usd_idr: fx, bi_rate: bi } = market;
  if (!fx && !bi) return null;
  return (
    <Card aria-labelledby="market-title" className="flex flex-col gap-3">
      <SectionTitle id="market-title">{t("title")}</SectionTitle>
      <dl className="grid grid-cols-2 gap-3">
        {fx && (
          <div className="flex flex-col gap-0.5 rounded-sm bg-bg p-3">
            <dt className="text-xs font-semibold text-muted">{t("usdIdr")}</dt>
            <dd className="tabular text-xl font-extrabold">{formatDecimal(fx.rate, locale, 0)}</dd>
            <dd className="text-[11px] leading-snug text-muted">{t("usdIdrNote", { date: formatDate(fx.rate_date, locale) })}</dd>
          </div>
        )}
        {bi && (
          <div className="flex flex-col gap-0.5 rounded-sm bg-bg p-3">
            <dt className="text-xs font-semibold text-muted">{t("biRate")}</dt>
            <dd className="tabular text-xl font-extrabold">{formatRate(bi.rate_pct, locale)}%</dd>
            <dd className="text-[11px] leading-snug text-muted">
              {t("biRateNote", { date: formatDate(bi.effective_date, locale) })} ·{" "}
              <a href={bi.source_url} target="_blank" rel="noopener noreferrer" className="font-semibold text-primary underline">
                {t("biRateSource")}<span className="sr-only"> {t("opensNew")}</span>
              </a>
            </dd>
          </div>
        )}
      </dl>
    </Card>
  );
}

/** Berita: judul + cuplikan + link ke sumber saja, tidak pernah isi artikel (hak cipta). */
export async function NewsCard({ items, locale }: { items: NewsItem[]; locale: AppLocale }) {
  const t = await getTranslations("Market");
  return (
    <Card aria-labelledby="news-title" className="flex flex-col gap-3">
      <div className="flex flex-col gap-1">
        <SectionTitle id="news-title">{t("newsTitle")}</SectionTitle>
        <p className="text-xs text-muted">{t("newsNote")}</p>
      </div>
      {items.length === 0 ? (
        <p className="text-sm text-muted">{t("newsEmpty")}</p>
      ) : (
        <ul className="-mx-2 flex flex-col">
          {items.map((n) => (
            <li key={n.id}>
              <a href={n.url} target="_blank" rel="noopener noreferrer" className="flex flex-col gap-1 rounded-sm px-2 py-2.5 hover:bg-bg">
                <span className="text-xs font-semibold text-muted">
                  {n.source} · <time dateTime={n.published_at}>{formatInstantDate(n.published_at, locale)}</time>
                </span>
                <span className="font-bold leading-snug">{n.title}<span className="sr-only"> {t("opensNew")}</span></span>
                {n.snippet && <span className="line-clamp-2 text-sm leading-relaxed text-muted">{n.snippet}</span>}
              </a>
            </li>
          ))}
        </ul>
      )}
    </Card>
  );
}
