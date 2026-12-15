import { Suspense } from "react";
import type { Metadata } from "next";
import { getLocale, getTranslations } from "next-intl/server";
import { cleanFilter, TransactionsSkeleton, TransactionsView } from "@/features/transactions/TransactionsView";
import type { AppLocale } from "@/lib/money";

type Props = PageProps<"/[locale]/transactions">;

export async function generateMetadata(): Promise<Metadata> {
  return { title: (await getTranslations("Txn"))("title") };
}

export default async function TransactionsPage({ searchParams }: Props) {
  const locale = (await getLocale()) as AppLocale;
  return (
    <Suspense fallback={<TransactionsSkeleton />}>
      <Content locale={locale} searchParams={searchParams} />
    </Suspense>
  );
}

async function Content({ locale, searchParams }: { locale: AppLocale; searchParams: Props["searchParams"] }) {
  return <TransactionsView filter={cleanFilter(await searchParams)} locale={locale} />;
}
