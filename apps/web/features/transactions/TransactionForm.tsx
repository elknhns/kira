"use client";

import { useMemo, useState, useTransition } from "react";
import { useLocale, useTranslations } from "next-intl";
import type { TransactionType } from "@kira/api-client";
import { Link, useRouter } from "@/i18n/navigation";
import type { AppLocale } from "@/lib/money";
import { MoneyInput, positive } from "@/components/ui/MoneyInput";
import { createCategory, recordTransaction, type TxnData } from "./actions";
import { errorKey, todayJakarta } from "./shared";

const input = "min-h-11 rounded-input border border-line bg-bg px-3 text-base font-normal text-text md:text-sm";
const primary = "min-h-12 rounded-full bg-primary px-5 font-bold text-on-primary hover:bg-primary/90 disabled:opacity-50";

/**
 * Form lengkap catat transaksi (TD §10.2): pengeluaran, pemasukan, transfer (beda mata uang =
 * tukar valas, nominal diterima diisi manual). Satu key idempotensi per isian form.
 */
export function TransactionForm({ data, canEdit }: { data: TxnData; canEdit: boolean }) {
  const t = useTranslations("Txn");
  const locale = useLocale() as AppLocale;
  const router = useRouter();
  const accounts = data.accounts;
  const [type, setType] = useState<TransactionType>("expense");
  const [amount, setAmount] = useState("");
  const [account, setAccount] = useState(accounts[0]?.id ?? "");
  const [toAccount, setToAccount] = useState(accounts[1]?.id ?? "");
  const [toAmount, setToAmount] = useState("");
  const [categories, setCategories] = useState(data.categories);
  const [category, setCategory] = useState("");
  const [envelope, setEnvelope] = useState("");
  const [date, setDate] = useState(todayJakarta);
  const [note, setNote] = useState("");
  const [newCat, setNewCat] = useState("");
  const [key, setKey] = useState(() => crypto.randomUUID());
  const [msg, setMsg] = useState<{ ok: boolean; text: string } | null>(null);
  const [pending, start] = useTransition();

  const from = accounts.find((a) => a.id === account);
  const to = accounts.find((a) => a.id === toAccount);
  const cats = useMemo(() => categories.filter((c) => c.kind === (type === "income" ? "income" : "expense")), [categories, type]);
  const fx = type === "transfer" && from && to && from.currency !== to.currency;
  // Amplop hanya bermakna untuk uang keluar dari akun on-budget.
  const needsEnvelope = type !== "income" && Boolean(from?.on_budget) && !(type === "transfer" && to?.on_budget);

  const pickCategory = (id: string) => {
    setCategory(id);
    const last = categories.find((c) => c.id === id)?.last_envelope_id;
    if (last) setEnvelope(last);
  };

  const addCategory = () =>
    start(async () => {
      const name = newCat.trim();
      if (!name) return;
      const res = await createCategory(name, type === "income" ? "income" : "expense");
      if (!res.ok) { setMsg({ ok: false, text: t(errorKey(res.code)) }); return; }
      if (!categories.some((c) => c.id === res.id)) {
        setCategories([...categories, { id: res.id, name, kind: type === "income" ? "income" : "expense", subtype: "custom" }]);
      }
      setCategory(res.id);
      setNewCat("");
    });

  const submit = () => {
    if (!positive(amount)) { setMsg({ ok: false, text: t("error.amount") }); return; }
    if (type !== "transfer" && !category) { setMsg({ ok: false, text: t("error.category") }); return; }
    if (type === "transfer" && (!toAccount || toAccount === account)) { setMsg({ ok: false, text: t("error.toAccount") }); return; }
    if (fx && !positive(toAmount)) { setMsg({ ok: false, text: t("error.toAmount") }); return; }
    start(async () => {
      setMsg(null);
      const res = await recordTransaction({
        type, date, amount, account_id: account,
        ...(type === "transfer" ? { to_account_id: toAccount, ...(fx ? { to_amount: toAmount } : {}) } : { category_id: category }),
        ...(needsEnvelope && envelope ? { envelope_id: envelope } : {}),
        ...(note.trim() ? { note: note.trim() } : {}),
      }, key);
      if (!res.ok) { setMsg({ ok: false, text: t(errorKey(res.code)) }); return; }
      // Isian baru = key baru; isian yang sama dikirim ulang tetap satu jurnal.
      setKey(crypto.randomUUID());
      setAmount(""); setToAmount(""); setNote("");
      setMsg({ ok: true, text: t("saved") });
      router.refresh();
    });
  };

  if (accounts.length === 0) {
    return <p className="rounded-card bg-surface p-5 text-sm text-muted">{t("noAccounts")} <Link href="/accounts" className="font-bold text-primary underline">{t("toAccounts")}</Link></p>;
  }

  const accountOptions = accounts.map((a) => <option key={a.id} value={a.id}>{a.name} · {a.currency}</option>);

  return (
    <form action={submit} className="flex flex-col gap-4">
      <div role="radiogroup" aria-label={t("typeLabel")} className="grid grid-cols-3 gap-1 rounded-input bg-line/70 p-1">
        {(["expense", "income", "transfer"] as const).map((k) => (
          <button key={k} type="button" role="radio" aria-checked={type === k} onClick={() => { setType(k); setCategory(""); setMsg(null); }}
            className={`min-h-11 rounded-input text-sm font-bold ${type === k ? "bg-surface text-text shadow-sm" : "text-muted"}`}>
            {t(`type.${k}`)}
          </button>
        ))}
      </div>

      <section className="flex flex-col gap-4 rounded-card bg-surface p-5">
        <MoneyInput id="txn-amount" label={t("amount")} value={amount} onChange={setAmount} locale={locale}
          prefix={from?.currency === "USD" ? "US$" : "Rp"} />

        <label className="flex flex-col gap-2 text-sm font-semibold">
          {t(type === "income" ? "toAccountLabel" : "fromAccount")}
          <select value={account} onChange={(e) => setAccount(e.target.value)} className={input}>{accountOptions}</select>
        </label>

        {type === "transfer" ? (
          <>
            <label className="flex flex-col gap-2 text-sm font-semibold">
              {t("toAccountLabel")}
              <select value={toAccount} onChange={(e) => setToAccount(e.target.value)} className={input}>{accountOptions}</select>
            </label>
            {fx && (
              <MoneyInput id="txn-to-amount" label={t("received", { currency: to!.currency })} value={toAmount} onChange={setToAmount}
                locale={locale} prefix={to!.currency === "USD" ? "US$" : "Rp"} />
            )}
          </>
        ) : (
          <div className="flex flex-col gap-2">
            <label className="flex flex-col gap-2 text-sm font-semibold">
              {t(type === "income" ? "source" : "category")}
              <select value={category} onChange={(e) => pickCategory(e.target.value)} className={input}>
                <option value="">{t("choose")}</option>
                {cats.map((c) => <option key={c.id} value={c.id}>{c.name}</option>)}
              </select>
            </label>
            <div className="flex gap-2">
              <input aria-label={t("newCategory")} placeholder={t("newCategory")} value={newCat} maxLength={60}
                onChange={(e) => setNewCat(e.target.value)} className={`${input} flex-1`} />
              <button type="button" onClick={addCategory} disabled={!newCat.trim() || pending || !canEdit}
                className="min-h-11 rounded-full border border-line px-4 text-sm font-bold disabled:opacity-50">{t("add")}</button>
            </div>
          </div>
        )}

        {needsEnvelope && (
          <label className="flex flex-col gap-2 text-sm font-semibold">
            {t("envelope")}
            <select value={envelope} onChange={(e) => setEnvelope(e.target.value)} className={input}>
              <option value="">{t("unassigned")}</option>
              {data.envelopes.map((e) => <option key={e.id} value={e.id}>{e.name}</option>)}
            </select>
          </label>
        )}

        <div className="grid grid-cols-2 gap-3">
          <label className="flex flex-col gap-2 text-sm font-semibold">
            {t("date")}
            <input type="date" value={date} max={todayJakarta()} onChange={(e) => setDate(e.target.value)} required className={input} />
          </label>
          <label className="flex flex-col gap-2 text-sm font-semibold">
            {t("note")}
            <input value={note} maxLength={140} placeholder={t("optional")} onChange={(e) => setNote(e.target.value)} className={input} />
          </label>
        </div>
      </section>

      <p className="rounded-card bg-surface p-4 text-sm text-muted">{t(`impact.${type}`)}</p>

      {msg && <p role={msg.ok ? "status" : "alert"} className={`text-sm ${msg.ok ? "text-ok-fg" : "text-danger"}`}>{msg.text}</p>}
      {!canEdit && <p className="text-sm font-semibold text-warn-fg">{t("demo")}</p>}
      <button type="submit" disabled={pending || !canEdit} className={primary}>{t(pending ? "saving" : "save")}</button>
    </form>
  );
}
