"use client";

import { useTranslations } from "next-intl";
import { Link, usePathname } from "@/i18n/navigation";
import { isActive, NAV_ITEMS } from "./items";

/** Navigasi bawah untuk layar < 768 px. Tombol Kira bulat 60 px, sedikit terangkat. */
export function BottomNav() {
  const t = useTranslations("Nav");
  const pathname = usePathname();
  return (
    <nav aria-label={t("label")}
      className="fixed inset-x-0 bottom-0 z-20 border-t border-line bg-surface/95 pb-[env(safe-area-inset-bottom)] backdrop-blur md:hidden">
      <ul className="mx-auto grid max-w-lg grid-cols-5">
        {NAV_ITEMS.map(({ key, href, Icon }) => {
          const active = isActive(pathname, href);
          if (key === "kira") {
            return (
              <li key={key} className="flex justify-center">
                <Link href={href} aria-current={active ? "page" : undefined}
                  className="-mt-5 flex flex-col items-center gap-1 text-xs font-bold text-primary">
                  <span className="flex size-[60px] items-center justify-center rounded-full bg-primary text-on-primary shadow-lg shadow-primary/30 ring-4 ring-surface">
                    <Icon width={26} height={26} />
                  </span>
                  {t(key)}
                </Link>
              </li>
            );
          }
          return (
            <li key={key}>
              <Link href={href} aria-current={active ? "page" : undefined}
                className={`flex min-h-16 flex-col items-center justify-center gap-1 text-xs font-semibold ${active ? "text-primary" : "text-muted"}`}>
                <Icon />
                {t(key)}
              </Link>
            </li>
          );
        })}
      </ul>
    </nav>
  );
}
