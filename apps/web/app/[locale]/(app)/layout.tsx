import { Suspense } from "react";
import { AppShell } from "@/components/nav/AppShell";
import { OnboardingGate } from "@/features/onboarding/gate";

export default function AppLayout({ children }: LayoutProps<"/[locale]">) {
  return (
    <AppShell>
      <Suspense fallback={null}>
        <OnboardingGate />
      </Suspense>
      {children}
    </AppShell>
  );
}
