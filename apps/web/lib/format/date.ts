import { INTL_LOCALE, type AppLocale } from "@/lib/money";

// Tanggal dari API berformat YYYY-MM-DD (tanpa zona waktu); selalu diformat dalam UTC
// supaya tidak bergeser sehari di zona waktu pengguna.

function parse(date: string): Date {
  return new Date(`${date.slice(0, 10)}T00:00:00Z`);
}

export function formatDate(date: string, locale: AppLocale, options: Intl.DateTimeFormatOptions = { dateStyle: "medium" }): string {
  return new Intl.DateTimeFormat(INTL_LOCALE[locale], { ...options, timeZone: "UTC" }).format(parse(date));
}

/** "Des" / "Dec" untuk sumbu grafik. */
export function formatMonthShort(date: string, locale: AppLocale): string {
  return formatDate(date, locale, { month: "short" });
}

/** "November 2026" untuk judul. */
export function formatMonthLong(month: string, locale: AppLocale): string {
  return formatDate(`${month.slice(0, 7)}-01`, locale, { month: "long", year: "numeric" });
}

/** "2026-12" ± n bulan, tanpa Date (zona waktu tidak ikut campur). */
export function shiftMonth(month: string, delta: number): string {
  const [y, m] = month.split("-").map((v) => parseInt(v, 10));
  const total = y * 12 + (m - 1) + delta;
  return `${Math.floor(total / 12)}-${String((total % 12) + 1).padStart(2, "0")}`;
}

/** Tanggal jatuh tempo berikutnya untuk tanggal-dalam-bulan `day`, dihitung dari `today` (YYYY-MM-DD). */
export function nextDayOfMonth(day: number, today: string): string {
  const t = parse(today);
  let y = t.getUTCFullYear();
  let m = t.getUTCMonth();
  if (t.getUTCDate() > day) m += 1;
  if (m > 11) {
    m = 0;
    y += 1;
  }
  const last = new Date(Date.UTC(y, m + 1, 0)).getUTCDate();
  return new Date(Date.UTC(y, m, Math.min(day, last))).toISOString().slice(0, 10);
}

/** Waktu RFC 3339 (mis. terbit berita) sebagai tanggal di Jakarta (WIB), tidak bergantung zona server. */
export function formatInstantDate(iso: string, locale: AppLocale): string {
  return new Intl.DateTimeFormat(INTL_LOCALE[locale], { dateStyle: "medium", timeZone: "Asia/Jakarta" }).format(new Date(iso));
}
