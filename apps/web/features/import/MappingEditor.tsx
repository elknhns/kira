"use client";

import { useTranslations } from "next-intl";
import type { CsvMapping } from "@kira/api-client";

const input = "min-h-11 rounded-input border border-line bg-bg px-3 text-base font-normal text-text md:text-sm";
const label = "flex flex-col gap-1.5 text-sm font-semibold";

type Props = {
  sample: string[][];
  delimiter: NonNullable<CsvMapping["delimiter"]>;
  mapping: CsvMapping;
  onChange: (m: CsvMapping) => void;
  onApply: () => void;
  pending: boolean;
};

/**
 * Pilih kolom dari baris contoh. Baris sebelum "lewati" diredupkan supaya terlihat mana judul
 * dan mana data. Nomor kolom tampil mulai 1; di API mulai 0.
 */
export function MappingEditor({ sample, delimiter, mapping, onChange, onApply, pending }: Props) {
  const t = useTranslations("Import");
  const width = Math.max(0, ...sample.map((r) => r.length));
  const skip = mapping.skip_rows ?? 0;
  const headerRow = sample[skip - 1] ?? [];
  const firstData = sample[skip] ?? [];
  const colLabel = (i: number) => {
    const name = headerRow[i]?.trim() || firstData[i]?.trim() || "";
    return `${t("column", { n: i + 1 })}${name ? ` · ${name.slice(0, 24)}` : ""}`;
  };
  const set = (patch: Partial<CsvMapping>) => onChange({ ...mapping, ...patch });
  const split = mapping.amount_col === undefined && (mapping.debit_col !== undefined || mapping.credit_col !== undefined);

  const colSelect = (id: string, value: number | undefined, onPick: (v: number | undefined) => void, optional = false) => (
    <select id={id} value={value ?? ""} onChange={(e) => onPick(e.target.value === "" ? undefined : Number(e.target.value))} className={input}>
      <option value="">{optional ? t("none") : t("pick")}</option>
      {Array.from({ length: width }, (_, i) => <option key={i} value={i}>{colLabel(i)}</option>)}
    </select>
  );

  return (
    <section className="flex flex-col gap-4 rounded-card bg-surface p-5">
      <div>
        <h2 className="font-bold">{t("mappingTitle")}</h2>
        <p className="text-sm text-muted">{t("mappingHint")}</p>
      </div>

      <div className="max-h-72 overflow-auto rounded-input border border-line">
        <table className="w-max min-w-full text-xs">
          <thead className="sticky top-0 bg-bg">
            <tr>
              <th scope="col" className="px-2 py-1.5 text-left text-muted">#</th>
              {Array.from({ length: width }, (_, i) => <th key={i} scope="col" className="px-2 py-1.5 text-left font-bold">{i + 1}</th>)}
            </tr>
          </thead>
          <tbody>
            {sample.map((row, r) => (
              <tr key={r} className={`border-t border-line ${r < skip ? "text-muted opacity-60" : ""}`}>
                <th scope="row" className="px-2 py-1 text-left font-normal text-muted">{r + 1}</th>
                {Array.from({ length: width }, (_, i) => <td key={i} className="max-w-56 truncate px-2 py-1">{row[i] ?? ""}</td>)}
              </tr>
            ))}
          </tbody>
        </table>
      </div>

      <div className="grid gap-3 sm:grid-cols-2">
        <label className={label}>
          {t("delimiter")}
          <select value={mapping.delimiter ?? delimiter} onChange={(e) => set({ delimiter: e.target.value as CsvMapping["delimiter"] })} className={input}>
            {(["comma", "semicolon", "tab"] as const).map((d) => <option key={d} value={d}>{t(`delim.${d}`)}</option>)}
          </select>
        </label>
        <label className={label}>
          {t("skipRows")}
          <input type="number" min={0} max={50} value={skip} onChange={(e) => set({ skip_rows: Math.min(50, Math.max(0, Number(e.target.value) || 0)) })} className={input} />
        </label>
        <label className={label} htmlFor="map-date">
          {t("dateCol")}
          {colSelect("map-date", mapping.date_col, (v) => set({ date_col: v }))}
        </label>
        <label className={label}>
          {t("dateFormat")}
          <select value={mapping.date_format ?? "dmy"} onChange={(e) => set({ date_format: e.target.value as CsvMapping["date_format"] })} className={input}>
            {(["dmy", "ymd", "mdy", "dm"] as const).map((f) => <option key={f} value={f}>{t(`format.${f}`)}</option>)}
          </select>
        </label>
        <label className={label} htmlFor="map-desc">
          {t("descCol")}
          {colSelect("map-desc", mapping.desc_cols?.[0], (v) => set({ desc_cols: v === undefined ? [] : [v, ...(mapping.desc_cols?.slice(1) ?? [])] }))}
        </label>
        <label className={label} htmlFor="map-desc2">
          {t("descCol2")}
          {colSelect("map-desc2", mapping.desc_cols?.[1],
            (v) => set({ desc_cols: [...(mapping.desc_cols?.slice(0, 1) ?? []), ...(v === undefined ? [] : [v])] }), true)}
        </label>
      </div>

      <fieldset className="flex flex-col gap-3">
        <legend className="mb-2 text-sm font-semibold">{t("amountMode")}</legend>
        <div role="radiogroup" className="grid grid-cols-2 gap-1 rounded-input bg-line/70 p-1">
          {([false, true] as const).map((isSplit) => (
            <button key={String(isSplit)} type="button" role="radio" aria-checked={split === isSplit}
              onClick={() => set(isSplit
                ? { amount_col: undefined, sign_col: undefined, debit_col: mapping.debit_col ?? mapping.amount_col, credit_col: mapping.credit_col }
                : { amount_col: mapping.amount_col ?? mapping.debit_col, debit_col: undefined, credit_col: undefined })}
              className={`min-h-11 rounded-input text-sm font-bold ${split === isSplit ? "bg-surface text-text shadow-sm" : "text-muted"}`}>
              {t(isSplit ? "amountSplit" : "amountSingle")}
            </button>
          ))}
        </div>
        <div className="grid gap-3 sm:grid-cols-2">
          {split ? (
            <>
              <label className={label} htmlFor="map-debit">
                {t("debitCol")}
                {colSelect("map-debit", mapping.debit_col, (v) => set({ debit_col: v }))}
              </label>
              <label className={label} htmlFor="map-credit">
                {t("creditCol")}
                {colSelect("map-credit", mapping.credit_col, (v) => set({ credit_col: v }))}
              </label>
            </>
          ) : (
            <>
              <label className={label} htmlFor="map-amount">
                {t("amountCol")}
                {colSelect("map-amount", mapping.amount_col, (v) => set({ amount_col: v }))}
              </label>
              <label className={label} htmlFor="map-sign">
                {t("signCol")}
                {colSelect("map-sign", mapping.sign_col, (v) => set({ sign_col: v }), true)}
              </label>
            </>
          )}
          <label className={label}>
            {t("decimalSep")}
            <select value={mapping.decimal_sep ?? ""} onChange={(e) => set({ decimal_sep: (e.target.value || undefined) as CsvMapping["decimal_sep"] })} className={input}>
              <option value="">{t("sep.auto")}</option>
              <option value=".">{t("sep.dot")}</option>
              <option value=",">{t("sep.comma")}</option>
            </select>
          </label>
          <label className="flex min-h-11 items-center gap-3 self-end text-sm">
            <input type="checkbox" checked={mapping.invert ?? false} onChange={(e) => set({ invert: e.target.checked })} className="size-5 accent-primary" />
            {t("invert")}
          </label>
        </div>
      </fieldset>

      <button type="button" onClick={onApply} disabled={pending}
        className="min-h-12 rounded-full border border-primary px-5 font-bold text-primary disabled:opacity-50">
        {t("applyMapping")}
      </button>
    </section>
  );
}
