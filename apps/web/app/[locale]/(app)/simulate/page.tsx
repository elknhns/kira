import { Suspense } from "react";
import { getLocale, getTranslations } from "next-intl/server";
import { NuqsAdapter } from "nuqs/adapters/next/app";
import type { SimulationBaseline } from "@kira/api-client";
import { ErrorNote, PageTitle } from "@/components/ui/Card";
import { ShareButton, SimulatorView } from "@/features/sim/SimulatorView";
import { api, unwrap } from "@/lib/api/server";
import type { AppLocale } from "@/lib/money";

export default async function SimulatePage() {
  const locale = (await getLocale()) as AppLocale;
  const t = await getTranslations("Simulate");
  // Judul di shell statis (PPR): tampil sebelum data baseline dari API selesai (LCP tidak menunggu API).
  return (
    <>
      <header className="flex items-start justify-between gap-3">
        <div className="flex flex-col gap-1">
          <PageTitle>{t("title")}</PageTitle>
          <p className="text-sm text-muted">{t("subtitle")}</p>
        </div>
        <ShareButton />
      </header>
      <Suspense fallback={<SimulateSkeleton />}>
        <SimulateContent locale={locale} />
      </Suspense>
    </>
  );
}

async function SimulateContent({ locale }: { locale: AppLocale }) {
  let baseline: SimulationBaseline;
  try {
    baseline = await unwrap(api().GET("/v1/simulation/baseline"));
  } catch {
    const t = await getTranslations("Simulate");
    return <ErrorNote>{t("loadError")}</ErrorNote>;
  }
  // NuqsAdapter membaca search params: harus di dalam Suspense (cacheComponents).
  return (
    <NuqsAdapter>
      <SimulatorView baseline={baseline} locale={locale} />
    </NuqsAdapter>
  );
}

function SimulateSkeleton() {
  return (
    <div aria-hidden className="flex animate-pulse flex-col gap-5">
      <div className="h-[420px] rounded-card bg-surface" />
      <div className="h-28 rounded-hero bg-hero/80" />
      <div className="h-56 rounded-card bg-surface" />
    </div>
  );
}
