import { Suspense } from "react";
import { getLocale } from "next-intl/server";
import { HomeSkeleton, HomeView } from "@/features/home/HomeView";
import type { AppLocale } from "@/lib/money";

export default async function HomePage() {
  const locale = (await getLocale()) as AppLocale;
  return (
    <Suspense fallback={<HomeSkeleton />}>
      <HomeView locale={locale} />
    </Suspense>
  );
}
