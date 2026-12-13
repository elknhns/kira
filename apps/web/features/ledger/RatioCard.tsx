import { getTranslations } from "next-intl/server";
import type { Debts } from "@kira/api-client";
import { formatMoney, formatPercent, abs, isNegative, type AppLocale } from "@/lib/money";
import { Card } from "@/components/ui/Card";
import { ZoneBadge } from "@/components/ui/ZoneBadge";

/** Rasio cicilan dengan skala zona 0–60% (aman < 30%, waspada 30–35%, bahaya ≥ 35%). */
export async function RatioCard({ debts, locale }: { debts: Debts; locale: AppLocale }) {
  const t = await getTranslations("Debts");
  const money = (a: string) => formatMoney(a, "IDR", locale);
  if (!debts.installment_ratio || !debts.zone) {
    return (
      <Card>
        <h2 className="font-extrabold">{t("ratioTitle")}</h2>
        <p className="mt-2 text-sm text-muted">{t("noIncome")}</p>
      </Card>
    );
  }
  const pct = formatPercent(debts.installment_ratio, locale);
  const zone = t(`zone_${debts.zone}`);
  // Posisi penanda di skala 0–60%: dihitung CSS dari string rasio, tanpa konversi ke number.
  const marker = `clamp(0%, calc(${debts.installment_ratio} / 0.6 * 100%), 100%)`;
  return (
    <Card aria-labelledby="ratio-title" className="flex flex-col gap-3">
      <div className="flex items-start justify-between gap-3">
        <div className="flex flex-col gap-1.5">
          <h2 id="ratio-title" className="font-extrabold">{t("ratioTitle")}</h2>
          <ZoneBadge zone={debts.zone} label={zone} />
        </div>
        <p className="tabular text-3xl font-extrabold">{pct}</p>
      </div>
      <div role="img" aria-label={t("ratioMeter", { pct, zone })} className="relative pt-1">
        <div className="flex h-2.5 overflow-hidden rounded-full">
          <div className="w-1/2 bg-zone-ok" />
          <div className="w-1/12 bg-zone-warn" />
          <div className="flex-1 bg-zone-danger" />
        </div>
        <div className="absolute top-0 h-4.5 w-1 -translate-x-1/2 rounded-full bg-text" style={{ left: marker }} />
      </div>
      <div aria-hidden className="relative h-4 text-[11px] text-muted">
        <span className="absolute left-0">{t("scale0")}</span>
        <span className="absolute left-1/2 -translate-x-1/2">{t("scaleWarn")}</span>
        <span className="absolute right-0">{t("scaleMax")}</span>
      </div>
      <p className="text-sm leading-relaxed">
        {t("ratioText", { installments: money(debts.monthly_installments), income: money(debts.monthly_income) })}{" "}
        {isNegative(debts.headroom)
          ? t("overText", { over: money(abs(debts.headroom)) })
          : t("headroomText", { headroom: money(debts.headroom) })}
      </p>
    </Card>
  );
}
