"use client";

import { useLocale } from "next-intl";
import { useSearchParams } from "next/navigation";
import { usePathname } from "@/i18n/navigation";
import type { Locale } from "@/i18n/routing";
import { LanguageToggle } from "./LanguageToggle";

/** Toggle ID | EN yang tetap di halaman (dan query) yang sedang dibuka. */
export function LanguageSwitch() {
  const locale = useLocale() as Locale;
  const pathname = usePathname();
  const query = Object.fromEntries(useSearchParams().entries());
  return <LanguageToggle locale={locale} href={{ pathname, query }} />;
}
