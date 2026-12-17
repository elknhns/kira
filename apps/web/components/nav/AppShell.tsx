import { Suspense, type ReactNode } from "react";
import Image from "next/image";
import { useTranslations } from "next-intl";
import { Link } from "@/i18n/navigation";
import { BottomNav } from "./BottomNav";
import { ThemeToggle } from "@/components/theme/ThemeToggle";
import { AccountBadge, AccountFooter } from "@/features/auth/AccountBadge";
import { FeedbackButton } from "@/features/feedback/FeedbackButton";
import { QuickAddSlot } from "@/features/transactions/QuickAddSlot";
import { LanguageSwitch } from "./LanguageSwitch";
import { Sidebar } from "./Sidebar";

/**
 * Kerangka aplikasi: sidebar di ≥ 768 px, bar atas ringkas + navigasi bawah di HP.
 * Komponen yang membaca URL (pathname, query) dibungkus Suspense supaya kerangka tetap bisa di-prerender.
 */
export function AppShell({ children }: { children: ReactNode }) {
  const tp = useTranslations("Privacy");
  return (
    <div className="min-h-dvh md:flex">
      <Suspense fallback={<div className="hidden w-60 shrink-0 border-r border-line bg-surface md:block" />}>
        <Sidebar account={<Suspense fallback={<span className="h-11" />}><AccountBadge /></Suspense>} />
      </Suspense>
      <div className="min-w-0 flex-1">
        <header className="flex items-center justify-between gap-3 px-4 pt-4 md:hidden">
          <Link href="/" className="flex items-center gap-2">
            <Image src="/kira-icon.svg" alt="" width={32} height={32} priority />
            <Image src="/kira-wordmark.svg" alt="Kira" width={50} height={26} className="dark:hidden" />
            <Image src="/kira-wordmark-white.svg" alt="Kira" width={50} height={26} className="hidden dark:block" />
          </Link>
          <div className="flex items-center gap-2">
            <Suspense fallback={<span className="h-11 w-16" />}>
              <AccountBadge compact />
            </Suspense>
            <Suspense fallback={<span className="h-11 w-[86px]" />}>
              <LanguageSwitch />
            </Suspense>
            <ThemeToggle />
          </div>
        </header>
        <main className="mx-auto flex w-full max-w-3xl flex-col gap-5 px-4 pb-40 pt-4 sm:px-6 md:pb-28 md:pt-8">
          {children}
          {/* Di HP sidebar tidak ada: tombol feedback di akhir halaman. Ruang bawah ekstra untuk tombol + Tambah cepat. */}
          <footer className="flex flex-col items-center border-t border-line pt-2 md:hidden">
            <FeedbackButton />
            <Link href="/privacy" className="flex min-h-11 items-center text-sm font-semibold text-primary hover:underline">
              {tp("privacyLink")}
            </Link>
            <Suspense fallback={null}>
              <AccountFooter />
            </Suspense>
          </footer>
        </main>
      </div>
      <Suspense fallback={null}>
        <BottomNav />
      </Suspense>
      <Suspense fallback={null}>
        <QuickAddSlot />
      </Suspense>
    </div>
  );
}
