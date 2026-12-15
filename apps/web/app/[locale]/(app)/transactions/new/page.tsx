import { Suspense } from "react";
import type { Metadata } from "next";
import { getTranslations } from "next-intl/server";
import { Link } from "@/i18n/navigation";
import { ChevronLeftIcon } from "@/components/icons";
import { ErrorNote, PageTitle } from "@/components/ui/Card";
import { getSession } from "@/lib/auth/session";
import { transactionData } from "@/features/transactions/actions";
import { TransactionForm } from "@/features/transactions/TransactionForm";

export async function generateMetadata(): Promise<Metadata> {
  return { title: (await getTranslations("Txn"))("newTitle") };
}

export default async function NewTransactionPage() {
  const t = await getTranslations("Txn");
  return (
    <>
      <Link href="/transactions" className="-ml-2 flex min-h-11 w-fit items-center gap-1 rounded-full px-2 text-sm font-bold text-primary">
        <ChevronLeftIcon width={18} height={18} />
        {t("title")}
      </Link>
      <PageTitle>{t("newTitle")}</PageTitle>
      <Suspense fallback={<div aria-hidden className="h-96 animate-pulse rounded-card bg-surface" />}>
        <Form />
      </Suspense>
    </>
  );
}

async function Form() {
  const t = await getTranslations("Txn");
  const [data, session] = await Promise.all([transactionData(), getSession()]);
  if (!data) return <ErrorNote>{t("loadError")}</ErrorNote>;
  return <TransactionForm data={data} canEdit={Boolean(session)} />;
}
