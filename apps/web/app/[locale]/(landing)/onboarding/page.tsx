import { Suspense } from "react";
import type { Metadata } from "next";
import { getLocale, getTranslations } from "next-intl/server";
import { redirect } from "@/i18n/navigation";
import { getSession } from "@/lib/auth/session";
import { onboardedState } from "@/features/onboarding/gate";
import { OnboardingWizard } from "@/features/onboarding/OnboardingWizard";

export async function generateMetadata(): Promise<Metadata> {
  const t = await getTranslations("Onboarding");
  return { title: t("metaTitle"), robots: { index: false } };
}

async function Wizard() {
  const locale = await getLocale();
  const session = await getSession();
  if (!session) redirect({ href: "/login", locale });
  if ((await onboardedState()) === true) redirect({ href: "/", locale });
  return <OnboardingWizard name={session!.user.name} />;
}

export default function OnboardingPage() {
  return (
    <Suspense fallback={<main className="min-h-dvh" />}>
      <Wizard />
    </Suspense>
  );
}
