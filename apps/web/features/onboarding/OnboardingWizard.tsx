"use client";

import { useState, useTransition, type ReactNode } from "react";
import Image from "next/image";
import { useLocale, useTranslations } from "next-intl";
import type { OnboardingEnvelope } from "@kira/api-client";
import { Link, useRouter } from "@/i18n/navigation";
import type { AppLocale } from "@/lib/money";
import { MoneyInput, digits, grouped, positive } from "@/components/ui/MoneyInput";
import { completeOnboarding } from "./actions";

const input = "min-h-11 rounded-input border border-line bg-bg px-3 text-base font-normal text-text md:text-sm";
const primary = "min-h-11 rounded-full bg-primary px-5 text-sm font-bold text-on-primary hover:bg-primary/90 disabled:opacity-50";
const secondary = "min-h-11 rounded-full border border-line px-5 text-sm font-bold text-text hover:bg-bg disabled:opacity-50";

const STEPS = 4;

// Contoh amplop dari desain onboarding. Nominal rupiah utuh (string digit) atau persen gaji.
type Preset = { key: "food" | "rent" | "transport" | "emergency" | "house" | "zakat"; kind: "spending" | "goal"; mode: "monthly" | "pct"; value: string; on: boolean };
const PRESETS: Preset[] = [
  { key: "food", kind: "spending", mode: "monthly", value: "3000000", on: true },
  { key: "rent", kind: "spending", mode: "monthly", value: "2000000", on: false },
  { key: "transport", kind: "spending", mode: "monthly", value: "600000", on: true },
  { key: "emergency", kind: "goal", mode: "pct", value: "20", on: true },
  { key: "house", kind: "goal", mode: "pct", value: "10", on: false },
  { key: "zakat", kind: "spending", mode: "pct", value: "2.5", on: false },
];

/** Persen 0–100 dengan ≤ 2 desimal → seperseratus persen (bilangan bulat), atau null. */
function pctHundredths(v: string): number | null {
  const m = /^(\d{1,3})(?:\.(\d{1,2}))?$/.exec(v);
  if (!m) return null;
  return parseInt(m[1], 10) * 100 + parseInt((m[2] ?? "").padEnd(2, "0"), 10);
}

/**
 * Wizard awal user beta (M10): bahasa → akun pertama + saldo → gajian → amplop.
 * Tidak ada yang ditulis sebelum langkah terakhir: satu POST /v1/onboarding yang idempoten,
 * jadi menutup tab di tengah jalan tidak meninggalkan data setengah jadi.
 */
export function OnboardingWizard({ name }: { name: string }) {
  const t = useTranslations("Onboarding");
  const locale = useLocale() as AppLocale;
  const router = useRouter();
  const [step, setStep] = useState(0);
  const [account, setAccount] = useState({ name: "", subtype: "bank" as "bank" | "ewallet", balance: "", onBudget: true });
  const [income, setIncome] = useState("");
  const [payday, setPayday] = useState("25");
  const [envs, setEnvs] = useState(PRESETS);
  const [error, setError] = useState<string | null>(null);
  const [pending, start] = useTransition();

  const chosen = account.onBudget ? envs.filter((e) => e.on) : [];
  const pctTotal = chosen.filter((e) => e.mode === "pct").reduce((s, e) => s + (pctHundredths(e.value) ?? 0), 0);

  // Pesan kesalahan langkah ini, atau null bila boleh lanjut.
  function problem(): string | null {
    if (step === 1 && !account.name.trim()) return t("error.accountName");
    if (step === 2 && !positive(income)) return t("error.income");
    if (step === 3) {
      if (chosen.some((e) => (e.mode === "monthly" ? !positive(e.value) : !pctHundredths(e.value)))) return t("error.envelopeAmount");
      if (pctTotal > 10000) return t("error.pctTotal");
    }
    return null;
  }

  const next = () => {
    const p = problem();
    setError(p);
    if (!p) setStep((s) => s + 1);
  };

  const finish = () => {
    const p = problem();
    setError(p);
    if (p) return;
    const envelopes: OnboardingEnvelope[] = chosen.map((e) => ({
      name: t(`preset.${e.key}`), kind: e.kind,
      ...(e.mode === "monthly" ? { monthly_budget: e.value } : { pct: e.value }),
    }));
    start(async () => {
      const res = await completeOnboarding({
        locale,
        account: { name: account.name.trim(), subtype: account.subtype, balance: account.balance || "0", on_budget: account.onBudget },
        payday_day: parseInt(payday, 10),
        income,
        envelopes,
      });
      if (!res.ok) { setError(t(res.code === "INVALID_REQUEST" ? "error.invalid" : "error.generic")); return; }
      router.replace("/");
      router.refresh();
    });
  };

  const setEnv = (key: Preset["key"], patch: Partial<Preset>) => setEnvs((all) => all.map((e) => (e.key === key ? { ...e, ...patch } : e)));

  let body: ReactNode;
  if (step === 0) {
    body = (
      <>
        <fieldset className="flex flex-col gap-2">
          <legend className="mb-2 text-sm font-semibold">{t("language")}</legend>
          <div className="grid grid-cols-2 gap-2">
            {(["id", "en"] as const).map((l) => (
              <Link key={l} href="/onboarding" locale={l} aria-current={locale === l ? "true" : undefined}
                className={`flex min-h-11 items-center justify-center rounded-input border text-sm font-bold ${locale === l ? "border-primary bg-primary text-on-primary" : "border-line text-text hover:bg-bg"}`}>
                {l === "id" ? "Bahasa Indonesia" : "English"}
              </Link>
            ))}
          </div>
        </fieldset>
        <div className="flex flex-col gap-1 text-sm">
          <span className="font-semibold">{t("currency")}</span>
          <span className="text-muted">{t("currencyNote")}</span>
        </div>
      </>
    );
  } else if (step === 1) {
    body = (
      <>
        <label className="flex flex-col gap-2 text-sm font-semibold">
          {t("accountName")}
          <input value={account.name} maxLength={60} placeholder={t("accountNamePlaceholder")} autoComplete="off"
            onChange={(e) => setAccount({ ...account, name: e.target.value })} className={input} />
        </label>
        <fieldset className="flex flex-col gap-2">
          <legend className="mb-2 text-sm font-semibold">{t("accountType")}</legend>
          <div className="grid grid-cols-2 gap-2">
            {(["bank", "ewallet"] as const).map((s) => (
              <label key={s} className={`flex min-h-11 cursor-pointer items-center justify-center rounded-input border text-sm font-bold has-focus-visible:outline-2 has-focus-visible:outline-primary ${account.subtype === s ? "border-primary bg-primary text-on-primary" : "border-line text-text hover:bg-bg"}`}>
                <input type="radio" name="subtype" value={s} checked={account.subtype === s} className="sr-only"
                  onChange={() => setAccount({ ...account, subtype: s })} />
                {t(`subtype.${s}`)}
              </label>
            ))}
          </div>
          <p className="text-xs text-muted">{t("moreAccountsLater")}</p>
        </fieldset>
        <MoneyInput id="balance" label={t("balance")} value={account.balance} locale={locale}
          onChange={(balance) => setAccount({ ...account, balance })} />
        <label className="flex items-start gap-3 text-sm">
          <input type="checkbox" checked={account.onBudget} onChange={(e) => setAccount({ ...account, onBudget: e.target.checked })}
            className="mt-0.5 size-5 accent-primary" />
          <span>
            <span className="font-semibold">{t("onBudget")}</span>
            <span className="block text-muted">{t("onBudgetHelp")}</span>
          </span>
        </label>
      </>
    );
  } else if (step === 2) {
    body = (
      <>
        <MoneyInput id="income" label={t("income")} value={income} locale={locale} onChange={setIncome} />
        <label className="flex flex-col gap-2 text-sm font-semibold">
          {t("payday")}
          <select value={payday} onChange={(e) => setPayday(e.target.value)} className={input}>
            {Array.from({ length: 31 }, (_, i) => String(i + 1)).map((d) => (
              <option key={d} value={d}>{t("paydayOption", { day: d })}</option>
            ))}
          </select>
        </label>
        <p className="text-sm text-muted">{t("paydayAccount", { account: account.name.trim() })}</p>
      </>
    );
  } else {
    body = account.onBudget ? (
      <>
        <p className="text-sm text-muted">{t("envelopesHelp")}</p>
        <ul className="flex flex-col gap-2">
          {envs.map((e) => (
            <li key={e.key} className="flex items-center gap-3 rounded-input border border-line px-3 py-2">
              <input id={`env-${e.key}`} type="checkbox" checked={e.on} onChange={(ev) => setEnv(e.key, { on: ev.target.checked })}
                className="size-5 shrink-0 accent-primary" />
              <label htmlFor={`env-${e.key}`} className="flex-1 text-sm">
                <span className="font-semibold">{t(`preset.${e.key}`)}</span>
                <span className="block text-xs text-muted">{t(e.kind === "goal" ? "kindGoal" : "kindSpending")}</span>
              </label>
              <span className="flex items-center gap-1 text-sm text-muted">
                {e.mode === "monthly" && <span>Rp</span>}
                <input aria-label={t("amountFor", { name: t(`preset.${e.key}`) })} inputMode={e.mode === "pct" ? "decimal" : "numeric"}
                  disabled={!e.on} autoComplete="off"
                  value={e.mode === "monthly" ? grouped(e.value, locale) : e.value}
                  onChange={(ev) => setEnv(e.key, { value: e.mode === "monthly" ? digits(ev.target.value) : ev.target.value.replace(",", ".").replace(/[^\d.]/g, "").slice(0, 6) })}
                  className={`min-h-11 rounded-input border border-line bg-bg px-2 text-right text-base tabular-nums text-text disabled:opacity-50 md:text-sm ${e.mode === "pct" ? "w-16" : "w-28"}`} />
                <span>{e.mode === "pct" ? t("pctOfIncome") : t("perMonth")}</span>
              </span>
            </li>
          ))}
        </ul>
        <p className="text-xs text-muted">{t("envelopesLater")}</p>
      </>
    ) : (
      <p className="text-sm text-muted">{t("envelopesOffBudget")}</p>
    );
  }

  const titles = ["stepLanguage", "stepAccount", "stepPayday", "stepEnvelopes"] as const;

  return (
    <main className="mx-auto flex min-h-dvh w-full max-w-md flex-col justify-center gap-6 px-4 py-10">
      <div className="flex items-center gap-2 self-center">
        <Image src="/kira-icon.svg" alt="" width={40} height={40} priority />
        <Image src="/kira-wordmark.svg" alt="Kira" width={62} height={32} className="dark:hidden" />
        <Image src="/kira-wordmark-white.svg" alt="Kira" width={62} height={32} className="hidden dark:block" />
      </div>

      <section aria-labelledby="onboarding-title" className="flex flex-col gap-5 rounded-card bg-surface p-5">
        <div className="flex flex-col gap-3">
          {step === 0 && <p className="text-sm text-muted">{t("welcome", { name })}</p>}
          <p className="text-xs font-semibold uppercase tracking-wide text-muted">{t("progress", { step: step + 1, total: STEPS })}</p>
          <div className="grid grid-cols-4 gap-1" aria-hidden>
            {Array.from({ length: STEPS }, (_, i) => (
              <span key={i} className={`h-1 rounded-full ${i <= step ? "bg-primary" : "bg-line"}`} />
            ))}
          </div>
          <h1 id="onboarding-title" className="text-xl font-extrabold">{t(titles[step])}</h1>
        </div>

        {body}

        {error && <p role="alert" className="text-sm text-danger">{error}</p>}

        <div className="flex gap-2">
          {step > 0 && (
            <button type="button" onClick={() => { setError(null); setStep(step - 1); }} disabled={pending} className={secondary}>{t("back")}</button>
          )}
          {step < STEPS - 1 ? (
            <button type="button" onClick={next} className={`${primary} flex-1`}>{t("next")}</button>
          ) : (
            <button type="button" onClick={finish} disabled={pending} className={`${primary} flex-1`}>{t(pending ? "saving" : "finish")}</button>
          )}
        </div>
      </section>

      <p className="text-center text-xs text-muted">{t("footer")}</p>
    </main>
  );
}
