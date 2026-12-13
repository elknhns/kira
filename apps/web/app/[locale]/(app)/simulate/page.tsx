import { Suspense } from "react";
import { getLocale, getTranslations } from "next-intl/server";
import { NuqsAdapter } from "nuqs/adapters/next/app";
import type { SimulationBaseline } from "@kira/api-client";
import { ErrorNote } from "@/components/ui/Card";
import { SimulatorView } from "@/features/sim/SimulatorView";
import { api, unwrap } from "@/lib/api/server";
import type { AppLocale } from "@/lib/money";

export default async function SimulatePage() {
  const locale = (await getLocale()) as AppLocale;
  return (
    <Suspense fallback={<SimulateSkeleton />}>
      <SimulateContent locale={locale} />
    </Suspense>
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
      <div className="h-16 w-64 rounded-lg bg-line" />
      <div className="h-[420px] rounded-card bg-surface" />
      <div className="h-28 rounded-hero bg-hero/80" />
      <div className="h-56 rounded-card bg-surface" />
    </div>
  );
}
