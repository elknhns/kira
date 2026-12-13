import { Suspense } from "react";
import { getLocale } from "next-intl/server";
import { AccountsSkeleton, AccountsView, type AccountsTab } from "@/features/ledger/AccountsView";
import type { AppLocale } from "@/lib/money";

export default async function AccountsPage({ searchParams }: PageProps<"/[locale]/accounts">) {
  const locale = (await getLocale()) as AppLocale;
  return (
    <Suspense fallback={<AccountsSkeleton />}>
      <AccountsContent locale={locale} searchParams={searchParams} />
    </Suspense>
  );
}

async function AccountsContent({ locale, searchParams }: { locale: AppLocale; searchParams: PageProps<"/[locale]/accounts">["searchParams"] }) {
  const { tab } = await searchParams;
  return <AccountsView locale={locale} tab={(tab === "debts" ? "debts" : "assets") satisfies AccountsTab} />;
}
