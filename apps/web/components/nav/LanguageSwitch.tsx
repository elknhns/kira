"use client";

import { useLocale, useTranslations } from "next-intl";
import { useSearchParams } from "next/navigation";
import { Link, usePathname } from "@/i18n/navigation";
import type { Locale } from "@/i18n/routing";

/** Pindah bahasa tanpa kehilangan halaman yang sedang dibuka. */
export function LanguageSwitch({ compact = false }: { compact?: boolean }) {
  const t = useTranslations("Header");
  const locale = useLocale() as Locale;
  const pathname = usePathname();
  const search = useSearchParams();
  const other: Locale = locale === "id" ? "en" : "id";
  const query = Object.fromEntries(search.entries());
  return (
    <Link href={{ pathname, query }} locale={other} aria-label={t("switchLanguageLabel")} lang={other}
      className={`flex min-h-11 items-center justify-center rounded-full border border-line bg-surface font-bold text-text hover:border-primary ${compact ? "px-3 text-xs" : "px-4 text-sm"}`}>
      {compact ? other.toUpperCase() : t("switchLanguage")}
    </Link>
  );
}
