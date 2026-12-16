"use client";

import { useId, useState, useTransition } from "react";
import { useTranslations } from "next-intl";
import type { RulePreview } from "@kira/api-client";
import { formatDate } from "@/lib/format/date";
import { formatMoney, type AppLocale } from "@/lib/money";
import { previewRule } from "./actions";

/**
 * Dry-run gajian berikutnya (TD §10.3): tampilkan pembagian tanpa menulis apa pun. Gaji yang
 * belum ada tidak bisa dijalankan; untuk user bersesi, gaji yang sudah tercatat muncul di
 * PaydayRunPanel. Untuk demo, tombol "Jalankan" tampil nonaktif sebagai penjelasan.
 */
export function RulePreviewPanel({ ruleId, locale, readOnly }: { ruleId: string; locale: AppLocale; readOnly: boolean }) {
  const t = useTranslations("Budget");
  const [preview, setPreview] = useState<RulePreview | null>(null);
  const [error, setError] = useState(false);
  const [income, setIncome] = useState("");
  const [pending, startTransition] = useTransition();
  const inputId = useId();
  const money = (a: string) => formatMoney(a, "IDR", locale);

  const run = (custom?: string) =>
    startTransition(async () => {
      const res = await previewRule(ruleId, custom);
      setError(!res.ok);
      if (res.ok) setPreview(res.preview);
    });

  return (
    <div className="flex flex-col gap-4">
      {!preview && (
        <button type="button" onClick={() => run()} disabled={pending}
          className="flex min-h-12 items-center justify-center rounded-full bg-primary px-5 font-bold text-on-primary disabled:opacity-60">
          {pending ? t("previewLoading") : t("previewButton")}
        </button>
      )}
      {error && <p role="alert" className="text-sm text-danger">{t("previewError")}</p>}

      {preview && (
        <section aria-live="polite" aria-labelledby={`${inputId}-title`} className="flex flex-col gap-3 rounded-sm border border-line p-4">
          <div className="flex flex-col gap-0.5">
            <h3 id={`${inputId}-title`} className="font-extrabold">{t("previewTitle")}</h3>
            <p className="text-sm text-muted">
              {preview.basis === "next_payday"
                ? t("previewBasisNext", { income: money(preview.income), date: formatDate(preview.date, locale) })
                : t("previewBasisCustom", { income: money(preview.income) })}
            </p>
          </div>
          <table className="w-full text-sm">
            <caption className="sr-only">{t("previewTitle")}</caption>
            <thead className="sr-only">
              <tr><th scope="col">{t("colEnvelope")}</th><th scope="col">{t("colAmount")}</th></tr>
            </thead>
            <tbody className="divide-y divide-line">
              {preview.lines.map((l, i) => (
                <tr key={`${l.envelope_id}-${i}`}>
                  <th scope="row" className="py-2 pr-3 text-left font-medium">
                    {l.envelope_name}
                    <span className="block text-xs font-normal text-muted">{t(`source_${l.source}`)}</span>
                  </th>
                  <td className="tabular py-2 text-right font-semibold">
                    {money(l.amount)}
                    {l.amount !== l.requested && (
                      <span className="block text-xs font-normal text-danger">{t("lineShort", { requested: money(l.requested) })}</span>
                    )}
                  </td>
                </tr>
              ))}
            </tbody>
            <tfoot>
              <tr className="border-t-2 border-line">
                <th scope="row" className="pt-2 pr-3 text-left font-medium text-muted">{t("leftover")}</th>
                <td className="tabular pt-2 text-right font-semibold">{money(preview.leftover)}</td>
              </tr>
            </tfoot>
          </table>
          {/* Nominal dari server selalu 4 desimal, jadi "0.0000" berarti tidak ada kekurangan. */}
          {preview.short !== "0.0000" && (
            <p className="rounded-input bg-warn-bg p-3 text-sm text-warn-fg">{t("shortNote", { short: money(preview.short) })}</p>
          )}

          <form className="flex flex-col gap-2" onSubmit={(e) => { e.preventDefault(); run(income || undefined); }}>
            <label htmlFor={inputId} className="text-sm font-semibold">{t("customLabel")}</label>
            <div className="flex gap-2">
              <input id={inputId} inputMode="numeric" autoComplete="off" placeholder="18345678" value={income}
                onChange={(e) => setIncome(e.target.value.replace(/\D/g, "").slice(0, 13))}
                className="tabular min-h-11 min-w-0 flex-1 rounded-input border border-line bg-surface px-3" />
              <button type="submit" disabled={pending} className="min-h-11 rounded-full border border-primary px-4 text-sm font-bold text-primary disabled:opacity-60">
                {t("customButton")}
              </button>
            </div>
          </form>

          {readOnly ? (
            <div className="flex flex-col gap-1.5 border-t border-line pt-3">
              <button type="button" disabled aria-describedby={`${inputId}-ro`}
                className="min-h-12 rounded-full bg-line px-5 font-bold text-muted">
                {t("runButton")}
              </button>
              <p id={`${inputId}-ro`} className="text-xs leading-relaxed text-muted">{t("readOnlyNote")}</p>
            </div>
          ) : (
            <p className="border-t border-line pt-3 text-xs leading-relaxed text-muted">{t("futureNote")}</p>
          )}
        </section>
      )}
    </div>
  );
}
