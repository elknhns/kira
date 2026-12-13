// Uang di sisi TypeScript: nominal selalu string desimal dari API.
// Dilarang mengubahnya ke number (presisi hilang di atas 2^53 dan pada pecahan).
// Intl.NumberFormat menerima string desimal dan memformatnya tanpa kehilangan presisi.

export type Currency = "IDR" | "USD";

const DISPLAY_DECIMALS: Record<Currency, number> = { IDR: 0, USD: 2 };
const INTL_LOCALE = { id: "id-ID", en: "en-US" } as const;

type Formattable = Parameters<Intl.NumberFormat["format"]>[0];

export function formatMoney(amount: string, currency: Currency, locale: "id" | "en"): string {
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

/** Format angka desimal non-uang (mis. kurs) tanpa mengubahnya ke number. */
export function formatDecimal(value: string, locale: "id" | "en", maxDigits = 2): string {
  return new Intl.NumberFormat(INTL_LOCALE[locale], { maximumFractionDigits: maxDigits }).format(value as Formattable);
}
