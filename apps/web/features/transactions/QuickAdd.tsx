"use client";

import { useRef, useState, useTransition, type KeyboardEvent } from "react";
import { useLocale, useTranslations } from "next-intl";
import { Link, useRouter } from "@/i18n/navigation";
import type { AppLocale } from "@/lib/money";
import { grouped, positive } from "@/components/ui/MoneyInput";
import { recordTransaction, transactionData, type TxnData } from "./actions";
import { errorKey, todayJakarta } from "./shared";

const KEYS = ["1", "2", "3", "4", "5", "6", "7", "8", "9", "000", "0", "⌫"] as const;
const chip = (on: boolean) =>
  `min-h-11 shrink-0 rounded-full border-[1.5px] px-4 text-sm font-bold ${on ? "border-primary bg-primary/10 text-text" : "border-line text-text"}`;

/**
 * Tambah cepat (PLAN M11: ≤ 10 detik di HP): nominal lewat keypad, satu ketuk kategori,
 * satu ketuk akun, simpan. Hanya pengeluaran rupiah; selebihnya lewat form lengkap.
 * Amplop mengikuti amplop terakhir kategori itu (kosong = Belum dialokasikan).
 */
export function QuickAdd() {
  const t = useTranslations("Txn");
  const locale = useLocale() as AppLocale;
  const router = useRouter();
  const dialog = useRef<HTMLDialogElement>(null);
  const [data, setData] = useState<TxnData | null>(null);
  const [digits, setDigits] = useState("");
  const [cat, setCat] = useState("");
  const [acct, setAcct] = useState("");
  const [key, setKey] = useState("");
  const [msg, setMsg] = useState<{ ok: boolean; text: string } | null>(null);
  const [pending, start] = useTransition();

  const open = () => {
    setDigits(""); setMsg(null); setKey(crypto.randomUUID());
    dialog.current?.showModal();
    start(async () => {
      const d = await transactionData();
      if (!d) { setMsg({ ok: false, text: t("error.generic") }); return; }
      setData(d);
      const cats = d.categories.filter((c) => c.kind === "expense");
      const accs = spendable(d);
      setCat((c) => (cats.some((x) => x.id === c) ? c : cats[0]?.id ?? ""));
      setAcct((a) => (accs.some((x) => x.id === a) ? a : accs[0]?.id ?? ""));
    });
  };

  const press = (k: (typeof KEYS)[number]) => {
    setMsg(null);
    if (k === "⌫") setDigits((d) => d.slice(0, -1));
    else setDigits((d) => (d + k).replace(/^0+/, "").slice(0, 12));
  };

  const onKey = (e: KeyboardEvent) => {
    if (/^\d$/.test(e.key)) { press(e.key as (typeof KEYS)[number]); e.preventDefault(); }
    else if (e.key === "Backspace" && !(e.target instanceof HTMLInputElement)) { press("⌫"); e.preventDefault(); }
  };

  const cats = data?.categories.filter((c) => c.kind === "expense") ?? [];
  const accs = data ? spendable(data) : [];
  const catName = cats.find((c) => c.id === cat)?.name ?? "";
  const acctObj = accs.find((a) => a.id === acct);

  const save = () => {
    if (!positive(digits)) { setMsg({ ok: false, text: t("error.amount") }); return; }
    if (!cat || !acctObj) { setMsg({ ok: false, text: t("error.category") }); return; }
    const envelope = acctObj.on_budget ? cats.find((c) => c.id === cat)?.last_envelope_id : undefined;
    start(async () => {
      const res = await recordTransaction({
        type: "expense", date: todayJakarta(), amount: digits, account_id: acct, category_id: cat,
        ...(envelope ? { envelope_id: envelope } : {}),
      }, key);
      if (!res.ok) { setMsg({ ok: false, text: t(errorKey(res.code)) }); return; }
      dialog.current?.close();
      router.refresh();
    });
  };

  return (
    <>
      <button type="button" onClick={open} aria-label={t("quickTitle")}
        className="fixed right-4 bottom-24 z-30 flex size-14 items-center justify-center rounded-full bg-primary text-3xl leading-none font-bold text-on-primary shadow-lg shadow-primary/30 md:right-8 md:bottom-8">
        +
      </button>
      <dialog ref={dialog} aria-labelledby="qa-title" onKeyDown={onKey}
        className="m-0 mt-auto w-full max-w-none rounded-t-[24px] bg-surface p-0 text-text backdrop:bg-black/40 md:m-auto md:max-w-md md:rounded-card">
        <form onSubmit={(e) => { e.preventDefault(); save(); }} className="flex flex-col gap-3 px-4 pt-3 pb-[max(1.25rem,env(safe-area-inset-bottom))]">
          <span aria-hidden className="h-1.5 w-10 self-center rounded-full bg-line md:hidden" />
          <div className="flex items-center justify-between">
            <h2 id="qa-title" className="text-lg font-extrabold">{t("type.expense")}</h2>
            <div className="flex items-center gap-1">
              <Link href="/transactions/new" onClick={() => dialog.current?.close()} className="flex min-h-11 items-center px-2 text-sm font-bold text-primary">{t("fullForm")}</Link>
              <button type="button" onClick={() => dialog.current?.close()} aria-label={t("close")} className="flex size-11 items-center justify-center text-xl text-muted">×</button>
            </div>
          </div>

          <p aria-live="polite" className="flex items-baseline justify-center gap-1.5">
            <span className="text-xl font-bold text-muted">Rp</span>
            <span className="tabular text-4xl font-extrabold tracking-tight">{grouped(digits || "0", locale)}</span>
          </p>

          {data && cats.length === 0 && <p className="text-sm text-muted">{t("noCategories")}</p>}
          <div role="radiogroup" aria-label={t("category")} className="-mx-4 flex gap-2 overflow-x-auto px-4 pb-1">
            {cats.map((c) => (
              <button key={c.id} type="button" role="radio" aria-checked={cat === c.id} onClick={() => setCat(c.id)} className={chip(cat === c.id)}>{c.name}</button>
            ))}
          </div>
          <div role="radiogroup" aria-label={t("fromAccount")} className="-mx-4 flex gap-2 overflow-x-auto px-4 pb-1">
            {accs.map((a) => (
              <button key={a.id} type="button" role="radio" aria-checked={acct === a.id} onClick={() => setAcct(a.id)} className={chip(acct === a.id)}>{a.name}</button>
            ))}
          </div>

          <div className="grid grid-cols-3 gap-2">
            {KEYS.map((k) => (
              <button key={k} type="button" onClick={() => press(k)} aria-label={k === "⌫" ? t("backspace") : k}
                className="min-h-12 rounded-input bg-bg text-xl font-bold text-text active:bg-line">{k}</button>
            ))}
          </div>

          {msg && <p role="alert" className="text-sm text-danger">{msg.text}</p>}
          <button type="submit" disabled={pending || !data}
            className="min-h-13 rounded-input bg-primary px-4 font-extrabold text-on-primary disabled:opacity-50">
            {pending ? t("saving") : catName && acctObj ? t("quickSave", { category: catName, account: acctObj.name }) : t("save")}
          </button>
        </form>
      </dialog>
    </>
  );
}

/** Akun untuk belanja sehari-hari: aset/kartu rupiah, yang on-budget lebih dulu. */
function spendable(d: TxnData) {
  return d.accounts
    .filter((a) => a.currency === "IDR" && ["bank", "ewallet", "cash", "credit_card", "paylater"].includes(a.subtype))
    .sort((a, b) => Number(b.on_budget) - Number(a.on_budget));
}
