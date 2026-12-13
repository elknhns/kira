import { getTranslations } from "next-intl/server";
import type { Installment } from "@kira/api-client";
import { formatMoney, type AppLocale } from "@/lib/money";

export async function InstallmentRow({ item, locale }: { item: Installment; locale: AppLocale }) {
  const t = await getTranslations("Credit");
  const money = (a: string) => formatMoney(a, "IDR", locale);
  return (
    <li className="flex items-start justify-between gap-4 py-3 first:pt-0 last:pb-0">
      <div className="flex min-w-0 flex-col">
        <span className="font-semibold">{item.description}</span>
        <span className="text-xs text-muted">{t("installmentLeft", { left: item.months_left, tenor: item.tenor_months })}</span>
      </div>
      <div className="flex shrink-0 flex-col items-end">
        <span className="tabular font-bold">{t("perMonth", { amount: money(item.monthly) })}</span>
        <span className="tabular text-xs text-muted">{t("installmentRemaining", { amount: money(item.remaining) })}</span>
      </div>
    </li>
  );
}
