// Uang di sisi TypeScript: nominal selalu string desimal dari API.
// Dilarang mengubahnya ke number untuk dihitung (presisi hilang di atas 2^53 dan pada pecahan).
// Intl.NumberFormat menerima string desimal dan memformatnya tanpa kehilangan presisi.
// Satu-satunya pengecualian: toPlotValue, untuk posisi piksel di grafik (bukan untuk angka yang ditampilkan).

export type Currency = "IDR" | "USD";
export type AppLocale = "id" | "en";

const DISPLAY_DECIMALS: Record<Currency, number> = { IDR: 0, USD: 2 };
export const INTL_LOCALE = { id: "id-ID", en: "en-US" } as const;

type Formattable = Parameters<Intl.NumberFormat["format"]>[0];

export function formatMoney(amount: string, currency: Currency, locale: AppLocale): string {
  const digits = DISPLAY_DECIMALS[currency];
  return new Intl.NumberFormat(INTL_LOCALE[locale], {
    style: "currency",
    currency,
    currencyDisplay: currency === "IDR" ? "narrowSymbol" : "symbol",
    minimumFractionDigits: digits,
    maximumFractionDigits: digits,
    roundingMode: "trunc",
  } as Intl.NumberFormatOptions).format(amount as Formattable);
}

/**
 * Nominal ringkas untuk sumbu grafik dan ringkasan: "Rp 186,4 jt" (id) / "Rp 186.4M" (en).
 * Menerima string desimal; nilai tick dari skala grafik juga boleh (sudah berupa angka plot).
 */
export function formatMoneyCompact(amount: string | number, locale: AppLocale, currency: Currency = "IDR", maxDigits = 1): string {
  return new Intl.NumberFormat(INTL_LOCALE[locale], {
    style: "currency",
    currency,
    currencyDisplay: currency === "IDR" ? "narrowSymbol" : "symbol",
    notation: "compact",
    maximumFractionDigits: maxDigits,
  }).format(amount as Formattable);
}

/** Format angka desimal non-uang (mis. kurs) tanpa mengubahnya ke number. */
export function formatDecimal(value: string, locale: AppLocale, maxDigits = 2): string {
  return new Intl.NumberFormat(INTL_LOCALE[locale], { maximumFractionDigits: maxDigits }).format(value as Formattable);
}

/** Pecahan desimal dari API ("0.1766") sebagai persen ("18%"). */
export function formatPercent(fraction: string, locale: AppLocale, maxDigits = 0): string {
  return new Intl.NumberFormat(INTL_LOCALE[locale], { style: "percent", maximumFractionDigits: maxDigits }).format(
    fraction as Formattable,
  );
}

/** Persen biasa dari API ("1.7500" = 1,75%) tanpa simbol, untuk disisipkan ke kalimat. */
export function formatRate(percent: string, locale: AppLocale): string {
  return formatDecimal(percent, locale, 2);
}

/** Nominal negatif? Dicek dari string, tanpa konversi ke number. */
export function isNegative(amount: string): boolean {
  return amount.trimStart().startsWith("-") && /[1-9]/.test(amount);
}

/** Nilai absolut sebagai string (membuang tanda minus). */
export function abs(amount: string): string {
  return amount.replace(/^\s*-/, "");
}

/**
 * Posisi piksel di grafik. Hanya untuk geometri (skala, tinggi batang, lebar aliran);
 * teks yang ditampilkan tetap memakai string asli lewat formatMoney/formatMoneyCompact.
 */
export function toPlotValue(amount: string): number {
  return Number.parseFloat(amount);
}
