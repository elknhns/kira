"use client";

import { useMemo, useState, useTransition } from "react";
import { useLocale, useTranslations } from "next-intl";
import type { CsvMapping, ImportDecision, ImportPreview, ImportRow } from "@kira/api-client";
import { Link, useRouter } from "@/i18n/navigation";
import { abs, formatMoney, isNegative, type AppLocale, type Currency } from "@/lib/money";
import { formatDate } from "@/lib/format/date";
import { commitImport, previewImport, savedMapping, type ImportData } from "./actions";
import { complete, guessMapping } from "./guess";
import { MappingEditor } from "./MappingEditor";

const input = "min-h-11 rounded-input border border-line bg-bg px-3 text-base font-normal text-text md:text-sm";
const MAX_BYTES = 1 << 20;
const CHUNK = 100;

/** Pilihan per baris. target: "c:<kategori>" atau "a:<akun transfer>"; kosong = belum dipilih. */
type Choice = { include: boolean; target: string; envelope: string };
type Summary = { created: number; existing: number; failed: { description: string; detail: string }[] };

function errorKey(code: string): string {
  switch (code) {
    case "DEMO_READ_ONLY": return "error.demo";
    case "INVALID_REQUEST": return "error.invalid";
    case "NOT_FOUND": return "error.notFound";
    default: return "error.generic";
  }
}

/**
 * Impor mutasi CSV (TD §10.3): pilih akun & file → Go membaca dengan pemetaan kolom (tersimpan
 * per akun, atau ditebak dari judul kolom) → pratinjau dengan kategori & status duplikat →
 * simpan per 100 baris. File tidak dikirim ke mana pun selain untuk dibaca, dan tidak disimpan.
 */
export function ImportView({ data, canEdit }: { data: ImportData; canEdit: boolean }) {
  const t = useTranslations("Import");
  const locale = useLocale() as AppLocale;
  const router = useRouter();
  const accounts = data.accounts.filter((a) => a.type === "asset" || a.type === "liability");
  const [account, setAccount] = useState(accounts[0]?.id ?? "");
  const [file, setFile] = useState<{ name: string; content: string } | null>(null);
  const [mapping, setMapping] = useState<CsvMapping>({});
  const [preview, setPreview] = useState<ImportPreview | null>(null);
  const [editing, setEditing] = useState(false);
  const [choices, setChoices] = useState<Record<string, Choice>>({});
  const [msg, setMsg] = useState<string | null>(null);
  const [progress, setProgress] = useState<string | null>(null);
  const [summary, setSummary] = useState<Summary | null>(null);
  const [pending, start] = useTransition();

  const acc = accounts.find((a) => a.id === account);
  const currency = (acc?.currency ?? "IDR") as Currency;
  const lastEnvelope = useMemo(() => new Map(data.categories.map((c) => [c.id, c.last_envelope_id ?? ""])), [data.categories]);

  const initChoices = (rows: ImportRow[]) =>
    Object.fromEntries(rows.map((r) => {
      const cat = r.suggested_category_id;
      return [r.key, { include: r.status === "new", target: cat ? `c:${cat}` : "", envelope: cat ? (lastEnvelope.get(cat) ?? "") : "" }];
    }));

  /** Baca file dengan pemetaan m; pemetaan belum lengkap → buka editor kolom. */
  const read = async (acctId: string, content: string, m: CsvMapping) => {
    const res = await previewImport(acctId, content, m);
    if (!res.ok) { setMsg(t(errorKey(res.code))); return; }
    setMapping({ ...m, delimiter: m.delimiter ?? res.data.delimiter });
    setPreview(res.data);
    setChoices(initChoices(res.data.rows));
    setEditing(!res.data.mapping_complete || (res.data.rows.length === 0 && res.data.lines > 0));
  };

  /** Pemetaan awal: yang tersimpan untuk akun ini, atau tebakan dari judul kolom. */
  const load = (acctId: string, content: string) =>
    start(async () => {
      setMsg(null); setSummary(null);
      let m = await savedMapping(acctId);
      if (!m) {
        const first = await previewImport(acctId, content, {});
        if (!first.ok) { setMsg(t(errorKey(first.code))); return; }
        m = { delimiter: first.data.delimiter, ...guessMapping(first.data.sample) };
      }
      await read(acctId, content, m);
    });

  const onFile = async (f: File | undefined) => {
    setPreview(null); setSummary(null); setMsg(null);
    if (!f) { setFile(null); return; }
    if (f.size > MAX_BYTES) { setFile(null); setMsg(t("error.tooBig")); return; }
    const content = await f.text();
    setFile({ name: f.name, content });
    load(account, content);
  };

  const onAccount = (id: string) => {
    setAccount(id);
    if (file) load(id, file.content);
  };

  const rows = preview?.rows ?? [];
  const counts = { new: 0, imported: 0, possible_duplicate: 0, invalid: 0 };
  for (const r of rows) counts[r.status]++;
  const chosen = rows.filter((r) => choices[r.key]?.include);
  const eligible = rows.filter((r) => r.status === "new" || r.status === "possible_duplicate");
  const allOn = eligible.length > 0 && eligible.every((r) => choices[r.key]?.include);

  const update = (key: string, patch: Partial<Choice>) => setChoices((c) => ({ ...c, [key]: { ...c[key], ...patch } }));
  const pickTarget = (r: ImportRow, target: string) =>
    update(r.key, { target, envelope: target.startsWith("c:") ? (lastEnvelope.get(target.slice(2)) || choices[r.key]?.envelope || "") : "" });

  const needsEnvelope = (r: ImportRow, target: string) => {
    if (!isNegative(r.amount) || !acc?.on_budget) return false;
    if (target.startsWith("a:")) return !accounts.find((a) => a.id === target.slice(2))?.on_budget;
    return true;
  };

  const decision = (r: ImportRow): ImportDecision => {
    const c = choices[r.key];
    return {
      key: r.key, date: r.date, description: r.description, amount: r.amount,
      ...(c.target.startsWith("c:") ? { category_id: c.target.slice(2) } : { transfer_account_id: c.target.slice(2) }),
      ...(needsEnvelope(r, c.target) && c.envelope ? { envelope_id: c.envelope } : {}),
    };
  };

  const save = () => {
    if (chosen.length === 0) { setMsg(t("error.nothing")); return; }
    if (chosen.some((r) => !choices[r.key].target)) { setMsg(t("error.target")); return; }
    start(async () => {
      setMsg(null);
      const total: Summary = { created: 0, existing: 0, failed: [] };
      const byKey = new Map(chosen.map((r) => [r.key, r]));
      for (let i = 0; i < chosen.length; i += CHUNK) {
        setProgress(t("saving", { done: i, total: chosen.length }));
        const res = await commitImport(account, mapping, chosen.slice(i, i + CHUNK).map(decision));
        if (!res.ok) {
          // Baris yang sudah tersimpan aman: menyimpan ulang tidak menggandakan.
          setProgress(null); setSummary(total.created ? total : null); setMsg(t(errorKey(res.code)));
          return;
        }
        total.created += res.data.created;
        total.existing += res.data.existing;
        total.failed.push(...res.data.failed.map((f) => ({ description: byKey.get(f.key)?.description ?? f.key, detail: f.detail })));
      }
      setProgress(null);
      setSummary(total);
      if (file) await read(account, file.content, mapping);
      router.refresh();
    });
  };

  if (accounts.length === 0) {
    return <p className="rounded-card bg-surface p-5 text-sm text-muted">{t("noAccounts")} <Link href="/accounts" className="font-bold text-primary underline">{t("toAccounts")}</Link></p>;
  }

  const categoryOptions = (income: boolean) => {
    const cats = data.categories.filter((c) => c.kind === (income ? "income" : "expense"));
    const others = accounts.filter((a) => a.id !== account && a.currency === currency);
    return (
      <>
        <option value="">{t("pickTarget")}</option>
        <optgroup label={t(income ? "incomeCats" : "expenseCats")}>
          {cats.map((c) => <option key={c.id} value={`c:${c.id}`}>{c.name}</option>)}
        </optgroup>
        {others.length > 0 && (
          <optgroup label={t(income ? "transferFrom" : "transferTo")}>
            {others.map((a) => <option key={a.id} value={`a:${a.id}`}>{a.name}</option>)}
          </optgroup>
        )}
      </>
    );
  };

  return (
    <div className="flex flex-col gap-4">
      {!canEdit && <p className="rounded-card bg-surface p-4 text-sm text-muted">{t("demoNote")}</p>}

      <section className="grid gap-4 rounded-card bg-surface p-5 sm:grid-cols-2">
        <label className="flex flex-col gap-2 text-sm font-semibold">
          {t("account")}
          <select value={account} onChange={(e) => onAccount(e.target.value)} className={input} disabled={pending}>
            {accounts.map((a) => <option key={a.id} value={a.id}>{a.name} · {a.currency}</option>)}
          </select>
        </label>
        <label className="flex flex-col gap-2 text-sm font-semibold">
          {t("file")}
          <input type="file" accept=".csv,.txt,text/csv,text/plain" disabled={pending}
            onChange={(e) => onFile(e.target.files?.[0])}
            className="min-h-11 rounded-input border border-line bg-bg px-3 py-2 text-sm font-normal file:mr-3 file:rounded-full file:border-0 file:bg-primary/10 file:px-3 file:py-1 file:font-bold file:text-primary" />
        </label>
        <p className="text-xs text-muted sm:col-span-2">{t("privacy")}</p>
      </section>

      {msg && <p role="alert" className="rounded-card bg-danger-bg p-4 text-sm font-semibold text-danger">{msg}</p>}
      {pending && !progress && <p role="status" className="text-sm text-muted">{t("reading")}</p>}

      {summary && (
        <section role="status" className="flex flex-col gap-2 rounded-card bg-surface p-5">
          <p className="font-bold">{t("done", { created: summary.created, existing: summary.existing })}</p>
          {summary.failed.length > 0 && (
            <>
              <p className="text-sm text-danger">{t("failed", { n: summary.failed.length })}</p>
              <ul className="list-disc pl-5 text-sm text-muted">
                {summary.failed.slice(0, 10).map((f, i) => <li key={i}>{f.description}: {f.detail}</li>)}
              </ul>
            </>
          )}
          <Link href={`/transactions?account=${account}`} className="w-fit text-sm font-bold text-primary underline">{t("seeTransactions")}</Link>
        </section>
      )}

      {preview && editing && (
        <MappingEditor sample={preview.sample} delimiter={preview.delimiter} mapping={mapping} onChange={setMapping} pending={pending}
          onApply={() => {
            if (!complete(mapping)) { setMsg(t("error.mapping")); return; }
            if (file) start(async () => { setMsg(null); await read(account, file.content, mapping); });
          }} />
      )}

      {preview && preview.mapping_complete && (
        <section className="flex flex-col gap-3">
          <div className="flex flex-wrap items-center justify-between gap-2">
            <p className="text-sm text-muted">
              {t("counts", { total: rows.length, new: counts.new, imported: counts.imported, dup: counts.possible_duplicate, invalid: counts.invalid, skipped: preview.skipped })}
            </p>
            {!editing && (
              <button type="button" onClick={() => setEditing(true)} className="min-h-11 text-sm font-bold text-primary">{t("editMapping")}</button>
            )}
          </div>

          {rows.length > 0 && (
            <label className="flex min-h-11 items-center gap-3 px-1 text-sm font-semibold">
              <input type="checkbox" checked={allOn} className="size-5 accent-primary"
                onChange={(e) => setChoices((c) => {
                  const next = { ...c };
                  for (const r of eligible) next[r.key] = { ...next[r.key], include: e.target.checked };
                  return next;
                })} />
              {t("selectAll")}
            </label>
          )}

          <ul className="flex flex-col gap-1.5">
            {rows.map((r) => {
              const c = choices[r.key];
              const locked = r.status === "imported" || r.status === "invalid";
              const out = isNegative(r.amount);
              return (
                <li key={r.key} className={`grid grid-cols-[auto_1fr_auto] items-start gap-x-3 gap-y-2 rounded-card bg-surface p-3 ${locked ? "opacity-60" : ""}`}>
                  <input type="checkbox" aria-label={t("include", { description: r.description })} checked={Boolean(c?.include)} disabled={locked}
                    onChange={(e) => update(r.key, { include: e.target.checked })} className="mt-1 size-5 accent-primary" />
                  <div className="min-w-0">
                    <p className="truncate text-sm font-semibold" title={r.description}>{r.description || "—"}</p>
                    <p className="text-xs text-muted">
                      {formatDate(r.date, locale)} · {t("line", { n: r.line })}
                      {r.status !== "new" && <> · <span className={r.status === "possible_duplicate" ? "font-bold text-warn-fg" : ""}>{t(`status.${r.status}`)}</span></>}
                      {r.error && <> · {t(`rowError.${r.error}`)}</>}
                    </p>
                  </div>
                  <p className={`text-right text-sm font-bold tabular-nums ${out ? "" : "text-ok-fg"}`}>
                    {out ? "−" : "+"}{formatMoney(abs(r.amount), currency, locale)}
                  </p>
                  {!locked && c?.include && (
                    <div className="col-span-3 grid gap-2 sm:col-start-2 sm:grid-cols-2">
                      <select aria-label={t("target")} value={c.target} onChange={(e) => pickTarget(r, e.target.value)} className={input}>
                        {categoryOptions(!out)}
                      </select>
                      {needsEnvelope(r, c.target) && (
                        <select aria-label={t("envelope")} value={c.envelope} onChange={(e) => update(r.key, { envelope: e.target.value })} className={input}>
                          <option value="">{t("unassigned")}</option>
                          {data.envelopes.map((e) => <option key={e.id} value={e.id}>{e.name}</option>)}
                        </select>
                      )}
                    </div>
                  )}
                </li>
              );
            })}
          </ul>

          {rows.length > 0 && (
            <div className="sticky bottom-24 flex flex-col gap-2 rounded-card bg-surface p-4 shadow-lg md:bottom-4">
              {progress && <p role="status" className="text-sm text-muted">{progress}</p>}
              <button type="button" onClick={save} disabled={pending || !canEdit || chosen.length === 0}
                className="min-h-12 rounded-full bg-primary px-5 font-bold text-on-primary hover:bg-primary/90 disabled:opacity-50">
                {t("save", { n: chosen.length })}
              </button>
            </div>
          )}
        </section>
      )}
    </div>
  );
}
