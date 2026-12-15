"use client";

import type { AppLocale } from "@/lib/money";

/** Hanya digit, tanpa nol di depan, maks 13 digit (triliun): rupiah utuh tanpa Number(). */
export const digits = (v: string) => v.replace(/\D/g, "").replace(/^0+(?=\d)/, "").slice(0, 13);
/** Pemisah ribuan sesuai bahasa, langsung pada string digit. */
export const grouped = (d: string, locale: AppLocale) => d.replace(/\B(?=(\d{3})+(?!\d))/g, locale === "id" ? "." : ",");
export const positive = (d: string) => /[1-9]/.test(d);

/** Input nominal utuh: menyimpan string digit, menampilkan dengan pemisah ribuan. */
export function MoneyInput({ value, onChange, label, locale, id, prefix = "Rp" }: {
  value: string; onChange: (d: string) => void; label: string; locale: AppLocale; id: string; prefix?: string;
}) {
  return (
    <label htmlFor={id} className="flex flex-col gap-2 text-sm font-semibold">
      {label}
      <span className="flex items-center gap-2 rounded-input border border-line bg-bg pl-3 focus-within:outline-2 focus-within:outline-primary">
        <span className="text-sm text-muted">{prefix}</span>
        <input id={id} inputMode="numeric" autoComplete="off" value={grouped(value, locale)} placeholder="0"
          onChange={(e) => onChange(digits(e.target.value))}
          className="min-h-11 w-full bg-transparent pr-3 text-base font-normal tabular-nums text-text outline-none md:text-sm" />
      </span>
    </label>
  );
}
