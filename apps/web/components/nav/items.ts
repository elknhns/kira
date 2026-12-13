import { CardIcon, ChartIcon, EnvelopeIcon, HomeIcon, SparkleIcon } from "@/components/icons";

export type NavKey = "home" | "accounts" | "kira" | "simulate" | "budget";

/** Urutan navigasi bawah (TD §11): Kira di tengah sebagai tombol utama. */
export const NAV_ITEMS: { key: NavKey; href: string; Icon: typeof HomeIcon }[] = [
  { key: "home", href: "/", Icon: HomeIcon },
  { key: "accounts", href: "/accounts", Icon: CardIcon },
  { key: "kira", href: "/assistant", Icon: SparkleIcon },
  { key: "simulate", href: "/simulate", Icon: ChartIcon },
  { key: "budget", href: "/budget", Icon: EnvelopeIcon },
];

export function isActive(pathname: string, href: string): boolean {
  return href === "/" ? pathname === "/" : pathname === href || pathname.startsWith(`${href}/`);
}
