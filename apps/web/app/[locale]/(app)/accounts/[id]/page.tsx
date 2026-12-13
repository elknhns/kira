import { Suspense } from "react";
import { getLocale } from "next-intl/server";
import { AccountDetailSkeleton, AccountDetailView } from "@/features/ledger/AccountDetailView";
import type { AppLocale } from "@/lib/money";

type Props = PageProps<"/[locale]/accounts/[id]">;

export default async function AccountPage({ params, searchParams }: Props) {
  const locale = (await getLocale()) as AppLocale;
  return (
    <Suspense fallback={<AccountDetailSkeleton />}>
      <AccountContent locale={locale} params={params} searchParams={searchParams} />
    </Suspense>
  );
}

async function AccountContent({ locale, params, searchParams }: { locale: AppLocale } & Pick<Props, "params" | "searchParams">) {
  const [{ id }, { cursor }] = await Promise.all([params, searchParams]);
  return <AccountDetailView id={id} cursor={typeof cursor === "string" ? cursor : undefined} locale={locale} />;
}
