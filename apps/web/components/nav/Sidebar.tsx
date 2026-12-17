"use client";

import type { ReactNode } from "react";
import Image from "next/image";
import { useTranslations } from "next-intl";
import { Link, usePathname } from "@/i18n/navigation";
import { SparkleIcon } from "@/components/icons";
import { ThemeToggle } from "@/components/theme/ThemeToggle";
import { FeedbackButton } from "@/features/feedback/FeedbackButton";
import { LanguageSwitch } from "./LanguageSwitch";
import { isActive, NAV_ITEMS } from "./items";

/** Sidebar untuk layar ≥ 768 px. "Tanya Kira" jadi tombol primary. */
export function Sidebar({ account }: { account: ReactNode }) {
  const t = useTranslations("Nav");
  const th = useTranslations("Header");
  const tp = useTranslations("Privacy");
  const pathname = usePathname();
  return (
    <aside className="sticky top-0 hidden h-dvh w-60 shrink-0 flex-col gap-6 border-r border-line bg-surface px-4 py-6 md:flex">
      <Link href="/" className="flex items-center gap-2 px-2">
        <Image src="/kira-wordmark.svg" alt="Kira" width={62} height={32} priority className="dark:hidden" />
        <Image src="/kira-wordmark-white.svg" alt="Kira" width={62} height={32} className="hidden dark:block" />
      </Link>
      <Link href="/assistant"
        className="flex min-h-11 items-center justify-center gap-2 rounded-full bg-primary px-4 text-sm font-bold text-on-primary hover:bg-primary/90">
        <SparkleIcon width={18} height={18} />
        {t("askKira")}
      </Link>
      <nav aria-label={t("label")}>
        <ul className="flex flex-col gap-1">
          {NAV_ITEMS.filter((i) => i.key !== "kira").map(({ key, href, Icon }) => {
            const active = isActive(pathname, href);
            return (
              <li key={key}>
                <Link href={href} aria-current={active ? "page" : undefined}
                  className={`flex min-h-11 items-center gap-3 rounded-sm px-3 text-sm font-semibold ${active ? "bg-primary/10 text-primary" : "text-text hover:bg-bg"}`}>
                  <Icon width={20} height={20} />
                  {t(key)}
                </Link>
              </li>
            );
          })}
        </ul>
      </nav>
      <div className="mt-auto flex flex-col gap-3 px-2">
        <FeedbackButton className="px-1" />
        <Link href="/about" className="flex min-h-11 items-center rounded-sm px-1 text-sm font-semibold text-primary hover:underline">
          {th("about")}
        </Link>
        <Link href="/privacy" className="flex min-h-11 items-center rounded-sm px-1 text-sm font-semibold text-primary hover:underline">
          {tp("privacyLink")}
        </Link>
        {account}
        <div className="flex items-center gap-2">
          <LanguageSwitch />
          <ThemeToggle />
        </div>
      </div>
    </aside>
  );
}
