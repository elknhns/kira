"use client";

import { useState, useTransition } from "react";
import { useLocale, useTranslations } from "next-intl";
import type { NewAccount } from "@kira/api-client";
import { useRouter } from "@/i18n/navigation";
import type { AppLocale } from "@/lib/money";
import { MoneyInput } from "@/components/ui/MoneyInput";
import { createAccount } from "./actions";

type Subtype = NewAccount["subtype"];
const ASSET: Subtype[] = ["bank", "ewallet", "cash", "money_market_fund", "gold"];
const DEBT: Subtype[] = ["credit_card", "paylater", "kta"];
const SPENDABLE: Subtype[] = ["bank", "ewallet", "cash"];

const input = "min-h-11 rounded-input border border-line bg-bg px-3 text-base font-normal text-text md:text-sm";
const primary = "min-h-11 rounded-full bg-primary px-5 text-sm font-bold text-on-primary hover:bg-primary/90 disabled:opacity-50";
const secondary = "min-h-11 rounded-full border border-line px-5 text-sm font-bold text-text hover:bg-bg disabled:opacity-50";

/** Tambah akun dari halaman Akun. Saldo awal jadi jurnal pembuka; tidak ada saldo yang "diketik" ke akun. */
export function AddAccount({ defaultKind }: { defaultKind: "asset" | "liability" }) {
  const t = useTranslations("Accounts");
  const ts = useTranslations("Subtype");
  const locale = useLocale() as AppLocale;
  const router = useRouter();
  const [open, setOpen] = useState(false);
  const [name, setName] = useState("");
  const [subtype, setSubtype] = useState<Subtype>(defaultKind === "asset" ? "bank" : "credit_card");
  const [currency, setCurrency] = useState<"IDR" | "USD">("IDR");
  const [balance, setBalance] = useState("");
  const [onBudget, setOnBudget] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [pending, start] = useTransition();

  const type = DEBT.includes(subtype) ? "liability" : "asset";
  const canBudget = type === "asset" && currency === "IDR" && SPENDABLE.includes(subtype);

  const reset = () => { setOpen(false); setName(""); setBalance(""); setError(null); };

  const submit = () => {
    if (!name.trim()) { setError(t("add.errorName")); return; }
    start(async () => {
      setError(null);
      const res = await createAccount({
        name: name.trim(), type, subtype, currency, opening_balance: balance || "0", on_budget: canBudget && onBudget,
      });
      if (!res.ok) {
        setError(t(res.code === "DEMO_READ_ONLY" ? "add.errorDemo" : res.code === "INVALID_REQUEST" ? "add.errorInvalid" : "add.errorGeneric"));
        return;
      }
      reset();
      router.refresh();
    });
  };

  if (!open) {
    return <button type="button" onClick={() => setOpen(true)} className={`${secondary} self-start`}>{t("add.open")}</button>;
  }
  return (
    <form action={submit} aria-labelledby="add-account-title" className="flex flex-col gap-4 rounded-card bg-surface p-5">
      <h2 id="add-account-title" className="text-lg font-extrabold">{t("add.title")}</h2>
      <label className="flex flex-col gap-2 text-sm font-semibold">
        {t("add.name")}
        <input value={name} onChange={(e) => setName(e.target.value)} maxLength={60} autoComplete="off" className={input} />
      </label>
      <label className="flex flex-col gap-2 text-sm font-semibold">
        {t("add.kind")}
        <select value={subtype} onChange={(e) => setSubtype(e.target.value as Subtype)} className={input}>
          <optgroup label={t("add.assets")}>
            {ASSET.map((s) => <option key={s} value={s}>{ts(s)}</option>)}
          </optgroup>
          <optgroup label={t("add.debts")}>
            {DEBT.map((s) => <option key={s} value={s}>{ts(s)}</option>)}
          </optgroup>
        </select>
      </label>
      <fieldset className="flex flex-col gap-2">
        <legend className="mb-2 text-sm font-semibold">{t("add.currency")}</legend>
        <div className="grid grid-cols-2 gap-2">
          {(["IDR", "USD"] as const).map((c) => (
            <label key={c} className={`flex min-h-11 cursor-pointer items-center justify-center rounded-input border text-sm font-bold has-focus-visible:outline-2 has-focus-visible:outline-primary ${currency === c ? "border-primary bg-primary text-on-primary" : "border-line text-text hover:bg-bg"}`}>
              <input type="radio" name="currency" value={c} checked={currency === c} onChange={() => setCurrency(c)} className="sr-only" />
              {c}
            </label>
          ))}
        </div>
      </fieldset>
      <MoneyInput id="opening-balance" label={t(type === "asset" ? "add.balance" : "add.owed")} value={balance} onChange={setBalance}
        locale={locale} prefix={currency === "IDR" ? "Rp" : "US$"} />
      {canBudget && (
        <label className="flex items-start gap-3 text-sm">
          <input type="checkbox" checked={onBudget} onChange={(e) => setOnBudget(e.target.checked)} className="mt-0.5 size-5 accent-primary" />
          <span>
            <span className="font-semibold">{t("add.onBudget")}</span>
            <span className="block text-muted">{t("add.onBudgetHelp")}</span>
          </span>
        </label>
      )}
      {error && <p role="alert" className="text-sm text-danger">{error}</p>}
      <div className="flex gap-2">
        <button type="button" onClick={reset} disabled={pending} className={secondary}>{t("add.cancel")}</button>
        <button type="submit" disabled={pending} className={`${primary} flex-1`}>{t(pending ? "add.saving" : "add.submit")}</button>
      </div>
    </form>
  );
}
