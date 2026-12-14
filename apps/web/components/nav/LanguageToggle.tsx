import type { ComponentProps } from "react";
import { useTranslations } from "next-intl";
import { Link } from "@/i18n/navigation";
import { routing, type Locale } from "@/i18n/routing";

type Href = ComponentProps<typeof Link>["href"];

/**
 * Toggle bahasa "ID | EN": bahasa aktif ditandai, bahasa lain berupa tautan ke halaman yang sama.
 * Tidak membaca URL sendiri supaya bisa dipakai di server component; pemanggil memberi `href`.
 */
export function LanguageToggle({ locale, href, dark = false }: { locale: Locale; href: Href; dark?: boolean }) {
  const t = useTranslations("Header");
  const frame = dark ? "border-white/30" : "border-line bg-surface";
  const active = dark ? "bg-mint text-hero" : "bg-primary text-on-primary";
  const idle = dark ? "text-[#cfe9e4] hover:text-white" : "text-muted hover:text-text";
  return (
    <div role="group" aria-label={t("language")} className={`flex min-h-11 w-fit items-center gap-0.5 rounded-full border p-1 ${frame}`}>
      {routing.locales.map((l) => {
        const cls = `flex h-9 min-w-9 items-center justify-center rounded-full px-2.5 text-xs font-bold tracking-wide`;
        return l === locale ? (
          <span key={l} aria-current="true" className={`${cls} ${active}`}>{l.toUpperCase()}</span>
        ) : (
          <Link key={l} href={href} locale={l} lang={l} aria-label={t("switchLanguageLabel")} className={`${cls} ${idle}`}>
            {l.toUpperCase()}
          </Link>
        );
      })}
    </div>
  );
}
