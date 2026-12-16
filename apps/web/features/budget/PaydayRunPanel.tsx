"use client";

import { useId, useState, useTransition } from "react";
import { useLocale, useTranslations } from "next-intl";
import type { RulePreview } from "@kira/api-client";
import { useRouter } from "@/i18n/navigation";
import { formatDate } from "@/lib/format/date";
import { formatMoney, type AppLocale } from "@/lib/money";
import { runRule, undoRun } from "./actions";

/**
 * Gaji sudah tercatat, aturan belum dijalankan (desain "Gajian"): tampilkan dry-run persis untuk
 * jurnal gaji itu, lalu user menekan "Jalankan sekarang". Tidak ada uang yang dipindah tanpa klik.
 */
export function PaydayRunPanel({ ruleId, entryId, preview }: { ruleId: string; entryId: string; preview: RulePreview }) {
  const t = useTranslations("Budget.run");
  const tb = useTranslations("Budget");
  const locale = useLocale() as AppLocale;
  const router = useRouter();
  const id = useId();
  const [error, setError] = useState<string | null>(null);
  const [pending, start] = useTransition();
  const money = (a: string) => formatMoney(a, "IDR", locale);

  const run = (skip: boolean) =>
    start(async () => {
      setError(null);
      const res = await runRule(ruleId, entryId, skip);
      if (!res.ok) { setError(t(res.code === "DEMO_READ_ONLY" ? "errorDemo" : "errorRun")); return; }
      router.refresh(); // kartu ini hilang; hasilnya tampil sebagai run terakhir (dengan tombol Batalkan)
    });

  return (
    <section aria-labelledby={`${id}-title`} className="flex flex-col gap-3 rounded-sm bg-warn-bg p-4 text-warn-fg">
      <div className="flex flex-col gap-1">
        <h3 id={`${id}-title`} className="text-sm font-extrabold">{t("title", { date: formatDate(preview.date, locale) })}</h3>
        <p className="tabular text-2xl font-extrabold text-text">{money(preview.income)}</p>
        <p className="text-sm text-text/80">{t("note")}</p>
      </div>
      <table className="w-full rounded-sm bg-surface text-sm text-text">
        <caption className="sr-only">{t("listTitle")}</caption>
        <thead className="sr-only">
          <tr><th scope="col">{tb("colEnvelope")}</th><th scope="col">{tb("colAmount")}</th></tr>
        </thead>
        <tbody className="divide-y divide-line">
          {preview.lines.map((l, i) => (
            <tr key={`${l.envelope_id}-${i}`}>
              <th scope="row" className="px-3 py-2 text-left font-medium">
                {l.envelope_name}
                <span className="block text-xs font-normal text-muted">{tb(`source_${l.source}`)}</span>
              </th>
              <td className="tabular px-3 py-2 text-right font-semibold">
                {money(l.amount)}
                {l.amount !== l.requested && <span className="block text-xs font-normal text-danger">{tb("lineShort", { requested: money(l.requested) })}</span>}
              </td>
            </tr>
          ))}
        </tbody>
        <tfoot>
          <tr className="border-t-2 border-line">
            <th scope="row" className="px-3 py-2 text-left font-medium text-muted">{tb("leftover")}</th>
            <td className="tabular px-3 py-2 text-right font-semibold">{money(preview.leftover)}</td>
          </tr>
        </tfoot>
      </table>
      {error && <p role="alert" className="text-sm text-danger">{error}</p>}
      <button type="button" onClick={() => run(false)} disabled={pending}
        className="min-h-12 rounded-full bg-primary px-5 font-bold text-on-primary hover:bg-primary/90 disabled:opacity-60">
        {pending ? t("running") : t("runNow")}
      </button>
      <button type="button" onClick={() => run(true)} disabled={pending}
        className="min-h-11 rounded-full px-5 text-sm font-bold text-text underline-offset-4 hover:underline disabled:opacity-60">
        {t("skip")}
      </button>
    </section>
  );
}

/** Batalkan run terakhir: jurnal balik di buku amplop, lalu gajinya bisa dijalankan lagi. */
export function UndoRunButton({ ruleId, runId }: { ruleId: string; runId: string }) {
  const t = useTranslations("Budget.run");
  const router = useRouter();
  const [confirming, setConfirming] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [pending, start] = useTransition();
  const secondary = "min-h-11 rounded-full border border-line px-4 text-sm font-bold text-text hover:bg-surface disabled:opacity-50";

  const undo = () =>
    start(async () => {
      setError(null);
      const res = await undoRun(ruleId, runId);
      if (!res.ok) { setConfirming(false); setError(t(res.code === "NOT_FOUND" ? "errorUndoArchived" : "errorUndo")); return; }
      router.refresh();
    });

  return (
    <div className="flex flex-col gap-2">
      {confirming ? (
        <>
          <p className="text-sm">{t("undoConfirmText")}</p>
          <div className="flex gap-2">
            <button type="button" onClick={() => setConfirming(false)} disabled={pending} className={secondary}>{t("cancel")}</button>
            <button type="button" onClick={undo} disabled={pending}
              className="min-h-11 flex-1 rounded-full border border-warn-fg bg-warn-bg px-4 text-sm font-bold text-warn-fg disabled:opacity-50">
              {t("undoConfirm")}
            </button>
          </div>
        </>
      ) : (
        <button type="button" onClick={() => setConfirming(true)} className={`${secondary} self-start text-warn-fg`}>{t("undo")}</button>
      )}
      {error && <p role="alert" className="text-sm text-danger">{error}</p>}
    </div>
  );
}
