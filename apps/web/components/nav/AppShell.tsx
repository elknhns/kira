import { Suspense, type ReactNode } from "react";
import Image from "next/image";
import { getTranslations } from "next-intl/server";
import { Link } from "@/i18n/navigation";
import { BottomNav } from "./BottomNav";
import { ThemeToggle } from "@/components/theme/ThemeToggle";
import { FeedbackButton } from "@/features/feedback/FeedbackButton";
import { LanguageSwitch } from "./LanguageSwitch";
import { Sidebar } from "./Sidebar";

/**
 * Kerangka aplikasi: sidebar di ≥ 768 px, bar atas ringkas + navigasi bawah di HP.
 * Komponen yang membaca URL (pathname, query) dibungkus Suspense supaya kerangka tetap bisa di-prerender.
 */
export async function AppShell({ children }: { children: ReactNode }) {
  const t = await getTranslations("Header");
  return (
    <div className="min-h-dvh md:flex">
      <Suspense fallback={<div className="hidden w-60 shrink-0 border-r border-line bg-surface md:block" />}>
        <Sidebar />
      </Suspense>
      <div className="min-w-0 flex-1">
        <header className="flex items-center justify-between gap-3 px-4 pt-4 md:hidden">
          <Link href="/" className="flex items-center gap-2">
            <Image src="/kira-icon.svg" alt="" width={32} height={32} priority />
            <Image src="/kira-wordmark.svg" alt="Kira" width={50} height={26} className="dark:hidden" />
            <Image src="/kira-wordmark-white.svg" alt="Kira" width={50} height={26} className="hidden dark:block" />
          </Link>
          <div className="flex items-center gap-2">
            <span title={t("demo")} className="rounded-input bg-warn-bg px-2 py-1 text-[11px] font-bold text-warn-fg">{t("demoShort")}</span>
            <Suspense fallback={<span className="h-11 w-[86px]" />}>
              <LanguageSwitch />
            </Suspense>
            <ThemeToggle />
          </div>
        </header>
        <main className="mx-auto flex w-full max-w-3xl flex-col gap-5 px-4 pb-32 pt-4 sm:px-6 md:pb-12 md:pt-8">
          {children}
          {/* Di HP sidebar tidak ada: tombol feedback di akhir halaman. */}
          <footer className="flex justify-center border-t border-line pt-2 md:hidden">
            <FeedbackButton />
          </footer>
        </main>
      </div>
      <Suspense fallback={null}>
        <BottomNav />
      </Suspense>
    </div>
  );
}
