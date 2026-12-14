"use client";

import { useEffect, useState, useSyncExternalStore } from "react";
import { useTranslations } from "next-intl";
import { MonitorIcon, MoonIcon, SunIcon } from "@/components/icons";
import { nextTheme, readTheme, resolveTheme, THEME_KEY, type Theme } from "./theme";

const DARK_QUERY = "(prefers-color-scheme: dark)";
const ICONS = { system: MonitorIcon, light: SunIcon, dark: MoonIcon };

const subscribeMounted = () => () => {};

/** Tombol tema: Sistem → Terang → Gelap. Label menyebut tema saat ini dan yang berikutnya. */
export function ThemeToggle() {
  const t = useTranslations("Theme");
  const mounted = useSyncExternalStore(subscribeMounted, () => true, () => false);
  const [theme, setTheme] = useState<Theme>(() => (typeof window === "undefined" ? "system" : readTheme()));

  useEffect(() => {
    const media = matchMedia(DARK_QUERY);
    const apply = () => { document.documentElement.dataset.theme = resolveTheme(theme, media.matches); };
    apply();
    media.addEventListener("change", apply);
    return () => media.removeEventListener("change", apply);
  }, [theme]);

  // Sebelum hydrate, pilihan di localStorage belum diketahui server: tampilkan ikon netral.
  const shown: Theme = mounted ? theme : "system";
  const Icon = ICONS[shown];
  const next = nextTheme(shown);
  return (
    <button type="button" aria-label={t("label", { current: t(shown), next: t(next) })} title={t(shown)}
      onClick={() => {
        setTheme(next);
        try { localStorage.setItem(THEME_KEY, next); } catch {}
      }}
      className="flex size-11 shrink-0 items-center justify-center rounded-full border border-line bg-surface text-muted hover:text-text">
      <Icon width={20} height={20} />
    </button>
  );
}
