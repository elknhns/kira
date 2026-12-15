import "server-only";
import { getLocale } from "next-intl/server";
import { redirect } from "@/i18n/navigation";
import { api } from "@/lib/api/server";
import { getSession } from "@/lib/auth/session";

/** Status onboarding user yang masuk; null untuk pengunjung demo atau bila API gagal. */
export async function onboardedState(): Promise<boolean | null> {
  const session = await getSession();
  if (!session) return null;
  const { data } = await api().GET("/v1/me");
  return data ? data.onboarded : null;
}

/**
 * Dipasang di layout aplikasi (dalam Suspense): user beta yang belum mengisi wizard diarahkan
 * ke /onboarding. Demo tidak tersentuh. API gagal = biarkan lewat, jangan kunci user di luar.
 */
export async function OnboardingGate() {
  if ((await onboardedState()) === false) redirect({ href: "/onboarding", locale: await getLocale() });
  return null;
}
