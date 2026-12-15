import { Suspense } from "react";
import type { Metadata } from "next";
import { getTranslations } from "next-intl/server";
import { Link } from "@/i18n/navigation";
import { ChevronLeftIcon } from "@/components/icons";
import { ErrorNote, PageTitle } from "@/components/ui/Card";
import { getSession } from "@/lib/auth/session";
import { importData } from "@/features/import/actions";
import { ImportView } from "@/features/import/ImportView";

export async function generateMetadata(): Promise<Metadata> {
  return { title: (await getTranslations("Import"))("title") };
}

export default async function ImportPage() {
  const t = await getTranslations("Import");
  const tx = await getTranslations("Txn");
  return (
    <>
      <Link href="/transactions" className="-ml-2 flex min-h-11 w-fit items-center gap-1 rounded-full px-2 text-sm font-bold text-primary">
        <ChevronLeftIcon width={18} height={18} />
        {tx("title")}
      </Link>
      <PageTitle>{t("title")}</PageTitle>
      <p className="-mt-2 text-sm text-muted">{t("intro")}</p>
      <Suspense fallback={<div aria-hidden className="h-64 animate-pulse rounded-card bg-surface" />}>
        <View />
      </Suspense>
    </>
  );
}

async function View() {
  const t = await getTranslations("Import");
  const [data, session] = await Promise.all([importData(), getSession()]);
  if (!data) return <ErrorNote>{t("loadError")}</ErrorNote>;
  return <ImportView data={data} canEdit={Boolean(session)} />;
}
