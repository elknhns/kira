"use client";

import { useState, useTransition } from "react";
import { useTranslations } from "next-intl";
import { useRouter } from "@/i18n/navigation";
import { archiveAccount, renameAccount } from "./actions";

const input = "min-h-11 flex-1 rounded-input border border-line bg-bg px-3 text-base font-normal text-text md:text-sm";
const secondary = "min-h-11 rounded-full border border-line px-5 text-sm font-bold text-text hover:bg-bg disabled:opacity-50";

/** Ganti nama & arsipkan akun. Arsip hanya untuk saldo nol supaya Σ amplop = Σ saldo on-budget tetap benar. */
export function AccountActions({ id, name, isZero }: { id: string; name: string; isZero: boolean }) {
  const t = useTranslations("Accounts");
  const router = useRouter();
  const [value, setValue] = useState(name);
  const [confirming, setConfirming] = useState(false);
  const [msg, setMsg] = useState<{ ok: boolean; text: string } | null>(null);
  const [pending, start] = useTransition();

  const fail = (code: string) =>
    setMsg({ ok: false, text: t(code === "ACCOUNT_NOT_EMPTY" ? "manage.notEmpty" : code === "DEMO_READ_ONLY" ? "add.errorDemo" : "add.errorGeneric") });

  const rename = () =>
    start(async () => {
      setMsg(null);
      const res = await renameAccount(id, value.trim());
      if (!res.ok) return fail(res.code);
      setMsg({ ok: true, text: t("manage.renamed") });
      router.refresh();
    });

  const archive = () =>
    start(async () => {
      setMsg(null);
      const res = await archiveAccount(id);
      if (!res.ok) { setConfirming(false); return fail(res.code); }
      router.replace("/accounts");
      router.refresh();
    });

  return (
    <section aria-labelledby="manage-title" className="flex flex-col gap-4 rounded-card bg-surface p-5">
      <h2 id="manage-title" className="font-extrabold">{t("manage.title")}</h2>
      <form action={rename} className="flex flex-col gap-2">
        <label htmlFor="account-name" className="text-sm font-semibold">{t("add.name")}</label>
        <div className="flex gap-2">
          <input id="account-name" value={value} onChange={(e) => setValue(e.target.value)} maxLength={60} required autoComplete="off" className={input} />
          <button type="submit" disabled={pending || !value.trim() || value.trim() === name} className={secondary}>{t("manage.save")}</button>
        </div>
      </form>
      <div className="flex flex-col gap-2 border-t border-line pt-4">
        <p className="text-sm text-muted">{t(isZero ? "manage.archiveHelp" : "manage.notEmpty")}</p>
        {confirming ? (
          <div className="flex gap-2">
            <button type="button" onClick={() => setConfirming(false)} disabled={pending} className={secondary}>{t("add.cancel")}</button>
            <button type="button" onClick={archive} disabled={pending}
              className="min-h-11 flex-1 rounded-full border border-danger bg-danger-bg px-5 text-sm font-bold text-danger disabled:opacity-50">
              {t("manage.archiveConfirm")}
            </button>
          </div>
        ) : (
          <button type="button" onClick={() => setConfirming(true)} disabled={!isZero || pending} className={`${secondary} self-start`}>
            {t("manage.archive")}
          </button>
        )}
      </div>
      {msg && <p role={msg.ok ? "status" : "alert"} className={`text-sm ${msg.ok ? "text-ok-fg" : "text-danger"}`}>{msg.text}</p>}
    </section>
  );
}
