import { Suspense } from "react";
import { getLocale } from "next-intl/server";
import { BudgetSkeleton, BudgetView } from "@/features/budget/BudgetView";
import type { AppLocale } from "@/lib/money";

export default async function BudgetPage({ searchParams }: PageProps<"/[locale]/budget">) {
  const locale = (await getLocale()) as AppLocale;
  return (
    <Suspense fallback={<BudgetSkeleton />}>
      <BudgetContent locale={locale} searchParams={searchParams} />
    </Suspense>
  );
}

async function BudgetContent({ locale, searchParams }: { locale: AppLocale; searchParams: PageProps<"/[locale]/budget">["searchParams"] }) {
  const { month } = await searchParams;
  // Bulan dari URL hanya diteruskan kalau berbentuk YYYY-MM; selain itu bulan berjalan.
  return <BudgetView locale={locale} month={typeof month === "string" && /^\d{4}-(0[1-9]|1[0-2])$/.test(month) ? month : undefined} />;
}
