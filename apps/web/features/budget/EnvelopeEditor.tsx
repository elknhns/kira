"use client";

import { useId, useState, useTransition } from "react";
import { useLocale, useTranslations } from "next-intl";
import { useRouter } from "@/i18n/navigation";
import { MoneyInput, positive } from "@/components/ui/MoneyInput";
import type { AppLocale } from "@/lib/money";
import { archiveEnvelope, moveFunds, renameEnvelope, reorderEnvelopes, setEnvelopeBudget, type ActionResult } from "./actions";

const input = "min-h-11 min-w-0 flex-1 rounded-input border border-line bg-bg px-3 text-base font-normal text-text md:text-sm";
const secondary = "min-h-11 rounded-full border border-line px-4 text-sm font-bold text-text hover:bg-bg disabled:opacity-50";
const primary = "min-h-11 rounded-full bg-primary px-5 text-sm font-bold text-on-primary hover:bg-primary/90 disabled:opacity-50";

export type EditableEnvelope = {
  id: string;
  name: string;
  kind: "spending" | "goal";
  /** Rupiah utuh sebagai string digit ("2500000"); "" bila belum ada budget. */
  budgeted: string;
  isZero: boolean;
};

/**
 * Atur satu amplop: budget bulan yang sedang dilihat, pindah dana, ganti nama, urutan, arsip.
 * Semua uang tetap ditulis oleh Go (ledger); komponen ini hanya mengirim niat user.
 */
export function EnvelopeEditor({ env, month, monthLabel, order, others, unassignedId }: {
  env: EditableEnvelope;
  month: string; // YYYY-MM
  monthLabel: string; // "Januari 2027"
  order: string[]; // id amplop spending+goal, urut tampilan
  others: { id: string; name: string }[];
  unassignedId: string;
}) {
  const t = useTranslations("Budget.manage");
  const locale = useLocale() as AppLocale;
  const router = useRouter();
  const uid = useId();
  const [budget, setBudget] = useState(env.budgeted);
  const [name, setName] = useState(env.name);
  const [direction, setDirection] = useState<"in" | "out">("in");
  const [other, setOther] = useState(unassignedId);
  const [amount, setAmount] = useState("");
  const [moveKey, setMoveKey] = useState(() => crypto.randomUUID());
  const [confirming, setConfirming] = useState(false);
  const [msg, setMsg] = useState<{ ok: boolean; text: string } | null>(null);
  const [pending, start] = useTransition();

  const errorText = (code: string) => {
    switch (code) {
      case "DEMO_READ_ONLY": return t("errorDemo");
      case "ENVELOPE_NOT_EMPTY": return t("notEmpty");
      case "ENVELOPE_IN_USE": return t("inUse");
      case "INVALID_REQUEST": return t("errorInvalid");
      default: return t("errorGeneric");
    }
  };
  const act = (fn: () => Promise<ActionResult>, done: string, after?: () => void) =>
    start(async () => {
      setMsg(null);
      const res = await fn();
      if (!res.ok) { setConfirming(false); setMsg({ ok: false, text: errorText(res.code) }); return; }
      after?.();
      setMsg({ ok: true, text: done });
      router.refresh();
    });

  const idx = order.indexOf(env.id);
  const swap = (delta: -1 | 1) => {
    const next = [...order];
    [next[idx], next[idx + delta]] = [next[idx + delta], next[idx]];
    act(() => reorderEnvelopes(next), t("moved"));
  };
  const move = () => {
    const [from, to] = direction === "in" ? [other, env.id] : [env.id, other];
    act(() => moveFunds(from, to, amount, moveKey), t("fundsMoved"), () => { setAmount(""); setMoveKey(crypto.randomUUID()); });
  };

  return (
    <div className="flex flex-col gap-4 border-t border-line pt-4">
      {env.kind === "spending" && (
        <form action={() => act(() => setEnvelopeBudget(env.id, month, budget || "0"), t("budgetSaved"))} className="flex items-end gap-2">
          <div className="min-w-0 flex-1">
            <MoneyInput id={`${uid}-budget`} label={t("budgetLabel", { month: monthLabel })} value={budget} onChange={setBudget} locale={locale} />
          </div>
          <button type="submit" disabled={pending || budget === env.budgeted} className={secondary}>{t("save")}</button>
        </form>
      )}

      <form action={move} className="flex flex-col gap-2" aria-labelledby={`${uid}-move`}>
        <p id={`${uid}-move`} className="text-sm font-semibold">{t("moveTitle")}</p>
        <div className="grid grid-cols-2 gap-1 rounded-sm bg-line/70 p-1" role="radiogroup" aria-labelledby={`${uid}-move`}>
          {(["in", "out"] as const).map((d) => (
            <button key={d} type="button" role="radio" aria-checked={direction === d} onClick={() => setDirection(d)}
              className={`min-h-11 rounded-input px-2 text-sm font-bold ${direction === d ? "bg-surface text-text shadow-sm" : "text-muted"}`}>
              {t(d === "in" ? "moveIn" : "moveOut")}
            </button>
          ))}
        </div>
        <label htmlFor={`${uid}-other`} className="flex flex-col gap-2 text-sm font-semibold">
          {t(direction === "in" ? "moveFrom" : "moveTo")}
          <select id={`${uid}-other`} value={other} onChange={(e) => setOther(e.target.value)} className={input}>
            <option value={unassignedId}>{t("unassigned")}</option>
            {others.map((o) => <option key={o.id} value={o.id}>{o.name}</option>)}
          </select>
        </label>
        <MoneyInput id={`${uid}-amount`} label={t("amount")} value={amount} onChange={setAmount} locale={locale} />
        <button type="submit" disabled={pending || !positive(amount)} className={`${primary} self-start`}>{t("moveButton")}</button>
      </form>

      <form action={() => act(() => renameEnvelope(env.id, name.trim()), t("renamed"))} className="flex flex-col gap-2">
        <label htmlFor={`${uid}-name`} className="text-sm font-semibold">{t("name")}</label>
        <div className="flex gap-2">
          <input id={`${uid}-name`} value={name} onChange={(e) => setName(e.target.value)} maxLength={40} required autoComplete="off" className={input} />
          <button type="submit" disabled={pending || !name.trim() || name.trim() === env.name} className={secondary}>{t("save")}</button>
        </div>
      </form>

      <div className="flex flex-wrap gap-2">
        <button type="button" onClick={() => swap(-1)} disabled={pending || idx <= 0} className={secondary}>{t("up")}</button>
        <button type="button" onClick={() => swap(1)} disabled={pending || idx < 0 || idx >= order.length - 1} className={secondary}>{t("down")}</button>
      </div>

      <div className="flex flex-col gap-2 border-t border-line pt-4">
        <p className="text-sm text-muted">{t(env.isZero ? "archiveHelp" : "notEmpty")}</p>
        {confirming ? (
          <div className="flex gap-2">
            <button type="button" onClick={() => setConfirming(false)} disabled={pending} className={secondary}>{t("cancel")}</button>
            <button type="button" onClick={() => act(() => archiveEnvelope(env.id), t("archived"))} disabled={pending}
              className="min-h-11 flex-1 rounded-full border border-danger bg-danger-bg px-5 text-sm font-bold text-danger disabled:opacity-50">
              {t("archiveConfirm")}
            </button>
          </div>
        ) : (
          <button type="button" onClick={() => setConfirming(true)} disabled={!env.isZero || pending} className={`${secondary} self-start`}>
            {t("archive")}
          </button>
        )}
      </div>
      {msg && <p role={msg.ok ? "status" : "alert"} className={`text-sm ${msg.ok ? "text-ok-fg" : "text-danger"}`}>{msg.text}</p>}
    </div>
  );
}
