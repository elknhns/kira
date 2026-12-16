"use client";

import { useId, useState, useTransition } from "react";
import { useLocale, useTranslations } from "next-intl";
import type { Rule, RuleActionInput } from "@kira/api-client";
import { useRouter } from "@/i18n/navigation";
import { MoneyInput, positive } from "@/components/ui/MoneyInput";
import type { AppLocale } from "@/lib/money";
import { saveRule } from "./actions";

type ActionType = RuleActionInput["type"];
const TYPES: ActionType[] = ["fund_budgets", "allocate_fixed", "allocate_pct", "allocate_rest_pct"];

/** Satu baris aksi selama diedit: nominal sebagai digit rupiah, persen sebagai teks. */
type Draft = { key: string; type: ActionType; envelope: string; amount: string; pct: string; monthOffset: 0 | 1 };

const input = "min-h-11 min-w-0 rounded-input border border-line bg-bg px-3 text-base font-normal text-text md:text-sm";
const secondary = "min-h-11 rounded-full border border-line px-4 text-sm font-bold text-text hover:bg-bg disabled:opacity-50";
const primary = "min-h-11 rounded-full bg-primary px-5 text-sm font-bold text-on-primary hover:bg-primary/90 disabled:opacity-50";

const PCT = /^\d{1,3}([.,]\d{1,2})?$/;

function fromRule(rule: Rule | null, defaultEnvelope: string): Draft[] {
  if (!rule) return [{ key: crypto.randomUUID(), type: "fund_budgets", envelope: defaultEnvelope, amount: "", pct: "", monthOffset: 0 }];
  return rule.actions.map((a) => ({
    key: crypto.randomUUID(),
    type: a.type,
    envelope: a.envelope_id ?? defaultEnvelope,
    amount: (a.amount ?? "").split(".")[0],
    pct: a.pct ?? "",
    monthOffset: a.month_offset === 1 ? 1 : 0,
  }));
}

/** Baris yang lengkap (nominal/persen terisi); yang belum lengkap memblokir simpan. */
function complete(d: Draft): boolean {
  switch (d.type) {
    case "fund_budgets": return true;
    case "allocate_fixed": return d.envelope !== "" && positive(d.amount);
    default: return d.envelope !== "" && PCT.test(d.pct);
  }
}

function toInput(d: Draft): RuleActionInput {
  switch (d.type) {
    case "fund_budgets": return { type: d.type, month_offset: d.monthOffset };
    case "allocate_fixed": return { type: d.type, envelope_id: d.envelope, amount: d.amount };
    default: return { type: d.type, envelope_id: d.envelope, pct: d.pct.replace(",", ".") };
  }
}

/**
 * Editor aturan gajian: nama, akun pemicu, aksi berurutan (urutan menentukan siapa dapat lebih
 * dulu kalau gaji kurang), aktif/nonaktif. Run lama tidak berubah; aturan baru berlaku untuk run
 * berikutnya. Validasi akhir (amplop milik user, total persen ≤ 100) tetap di Go.
 */
export function RuleEditor({ rule, incomeAccounts, envelopes, onDone }: {
  rule: Rule | null;
  incomeAccounts: { id: string; name: string }[];
  envelopes: { id: string; name: string }[];
  onDone?: () => void;
}) {
  const t = useTranslations("Budget.editor");
  const locale = useLocale() as AppLocale;
  const router = useRouter();
  const uid = useId();
  const firstEnvelope = envelopes[0]?.id ?? "";
  const [name, setName] = useState(rule?.name ?? t("defaultName"));
  const [income, setIncome] = useState(rule?.income_account_id ?? incomeAccounts[0]?.id ?? "");
  const [enabled, setEnabled] = useState(rule?.enabled ?? true);
  const [drafts, setDrafts] = useState<Draft[]>(() => fromRule(rule, firstEnvelope));
  const [msg, setMsg] = useState<{ ok: boolean; text: string } | null>(null);
  const [pending, start] = useTransition();

  const update = (key: string, patch: Partial<Draft>) => setDrafts((ds) => ds.map((d) => (d.key === key ? { ...d, ...patch } : d)));
  const remove = (key: string) => setDrafts((ds) => ds.filter((d) => d.key !== key));
  const shift = (i: number, delta: -1 | 1) =>
    setDrafts((ds) => {
      const next = [...ds];
      [next[i], next[i + delta]] = [next[i + delta], next[i]];
      return next;
    });
  const add = () => setDrafts((ds) => [...ds, { key: crypto.randomUUID(), type: "allocate_pct", envelope: firstEnvelope, amount: "", pct: "", monthOffset: 0 }]);

  const ready = name.trim() !== "" && income !== "" && drafts.length > 0 && drafts.every(complete);
  const save = () =>
    start(async () => {
      setMsg(null);
      const res = await saveRule(rule?.id ?? null, { name: name.trim(), income_account_id: income, enabled, actions: drafts.map(toInput) });
      if (!res.ok) {
        setMsg({ ok: false, text: t(res.code === "DEMO_READ_ONLY" ? "errorDemo" : res.code === "INVALID_REQUEST" ? "errorInvalid" : "errorGeneric") });
        return;
      }
      setMsg({ ok: true, text: t("saved") });
      router.refresh();
      onDone?.();
    });

  if (incomeAccounts.length === 0) return <p className="text-sm text-muted">{t("noIncome")}</p>;

  return (
    <form action={save} className="flex flex-col gap-4">
      <label htmlFor={`${uid}-name`} className="flex flex-col gap-2 text-sm font-semibold">
        {t("name")}
        <input id={`${uid}-name`} value={name} onChange={(e) => setName(e.target.value)} maxLength={40} required autoComplete="off" className={input} />
      </label>
      <label htmlFor={`${uid}-income`} className="flex flex-col gap-2 text-sm font-semibold">
        {t("trigger")}
        <select id={`${uid}-income`} value={income} onChange={(e) => setIncome(e.target.value)} className={input}>
          {incomeAccounts.map((a) => <option key={a.id} value={a.id}>{a.name}</option>)}
        </select>
      </label>

      <fieldset className="flex flex-col gap-3">
        <legend className="mb-1 text-sm font-semibold">{t("actions")}</legend>
        <p className="text-xs leading-relaxed text-muted">{t("actionsHelp")}</p>
        <ol className="flex flex-col gap-3">
          {drafts.map((d, i) => (
            <li key={d.key} className="flex flex-col gap-2 rounded-sm border border-line p-3">
              <div className="flex items-center justify-between gap-2">
                <span className="text-xs font-bold text-muted">{t("step", { n: i + 1 })}</span>
                <div className="flex gap-1">
                  <button type="button" onClick={() => shift(i, -1)} disabled={i === 0} aria-label={t("upStep", { n: i + 1 })} className={`${secondary} px-3`}>↑</button>
                  <button type="button" onClick={() => shift(i, 1)} disabled={i === drafts.length - 1} aria-label={t("downStep", { n: i + 1 })} className={`${secondary} px-3`}>↓</button>
                  <button type="button" onClick={() => remove(d.key)} disabled={drafts.length === 1} aria-label={t("removeStep", { n: i + 1 })} className={`${secondary} px-3`}>✕</button>
                </div>
              </div>
              <label className="flex flex-col gap-1 text-sm font-semibold">
                {t("type")}
                <select value={d.type} onChange={(e) => update(d.key, { type: e.target.value as ActionType })} className={input}>
                  {TYPES.map((ty) => <option key={ty} value={ty}>{t(`type_${ty}`)}</option>)}
                </select>
              </label>
              {d.type === "fund_budgets" ? (
                <label className="flex flex-col gap-1 text-sm font-semibold">
                  {t("month")}
                  <select value={d.monthOffset} onChange={(e) => update(d.key, { monthOffset: e.target.value === "1" ? 1 : 0 })} className={input}>
                    <option value={0}>{t("monthThis")}</option>
                    <option value={1}>{t("monthNext")}</option>
                  </select>
                </label>
              ) : (
                <>
                  <label className="flex flex-col gap-1 text-sm font-semibold">
                    {t("envelope")}
                    <select value={d.envelope} onChange={(e) => update(d.key, { envelope: e.target.value })} className={input}>
                      {envelopes.map((e) => <option key={e.id} value={e.id}>{e.name}</option>)}
                    </select>
                  </label>
                  {d.type === "allocate_fixed" ? (
                    <MoneyInput id={`${uid}-${i}-amount`} label={t("amount")} value={d.amount} onChange={(v) => update(d.key, { amount: v })} locale={locale} />
                  ) : (
                    <label className="flex flex-col gap-1 text-sm font-semibold">
                      {t(d.type === "allocate_pct" ? "pctOfIncome" : "pctOfRest")}
                      <span className="flex items-center gap-2">
                        <input inputMode="decimal" autoComplete="off" value={d.pct} placeholder="20"
                          onChange={(e) => update(d.key, { pct: e.target.value.replace(/[^\d.,]/g, "").slice(0, 6) })}
                          aria-invalid={d.pct !== "" && !PCT.test(d.pct)} className={`${input} w-24 flex-none`} />
                        <span className="text-sm text-muted">%</span>
                      </span>
                    </label>
                  )}
                </>
              )}
            </li>
          ))}
        </ol>
        <button type="button" onClick={add} disabled={drafts.length >= 20 || envelopes.length === 0} className={`${secondary} self-start`}>{t("addStep")}</button>
      </fieldset>

      <label className="flex min-h-11 items-center gap-3 text-sm font-semibold">
        <input type="checkbox" checked={enabled} onChange={(e) => setEnabled(e.target.checked)} className="size-5 accent-primary" />
        {t("enabled")}
      </label>
      {msg && <p role={msg.ok ? "status" : "alert"} className={`text-sm ${msg.ok ? "text-ok-fg" : "text-danger"}`}>{msg.text}</p>}
      <button type="submit" disabled={pending || !ready} className={`${primary} self-start`}>{t(rule ? "save" : "create")}</button>
    </form>
  );
}
