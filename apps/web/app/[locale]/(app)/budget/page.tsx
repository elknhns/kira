import { Suspense } from "react";
import { getLocale } from "next-intl/server";
import { BudgetSkeleton, BudgetView } from "@/features/budget/BudgetView";
import type { AppLocale } from "@/lib/money";

export default async function BudgetPage() {
  const locale = (await getLocale()) as AppLocale;
  return (
    <Suspense fallback={<BudgetSkeleton />}>
      <BudgetView locale={locale} />
    </Suspense>
  );
}
