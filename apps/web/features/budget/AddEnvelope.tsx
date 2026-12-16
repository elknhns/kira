"use client";

import { useState, useTransition } from "react";
import { useTranslations } from "next-intl";
import { useRouter } from "@/i18n/navigation";
import { createEnvelope } from "./actions";

const input = "min-h-11 rounded-input border border-line bg-bg px-3 text-base font-normal text-text md:text-sm";
const primary = "min-h-11 rounded-full bg-primary px-5 text-sm font-bold text-on-primary hover:bg-primary/90 disabled:opacity-50";
const secondary = "min-h-11 rounded-full border border-line px-5 text-sm font-bold text-text hover:bg-bg disabled:opacity-50";

/** Amplop baru masuk di urutan paling bawah dengan saldo nol; isi lewat "Pindahkan dana" atau aturan gajian. */
export function AddEnvelope() {
  const t = useTranslations("Budget.add");
  const router = useRouter();
  const [open, setOpen] = useState(false);
  const [name, setName] = useState("");
  const [kind, setKind] = useState<"spending" | "goal">("spending");
  const [error, setError] = useState<string | null>(null);
  const [pending, start] = useTransition();

  if (!open) {
    return <button type="button" onClick={() => setOpen(true)} className={`${secondary} self-start`}>{t("open")}</button>;
  }
  const submit = () =>
    start(async () => {
      setError(null);
      const res = await createEnvelope(name.trim(), kind);
      if (!res.ok) { setError(t(res.code === "DEMO_READ_ONLY" ? "errorDemo" : res.code === "INVALID_REQUEST" ? "errorInvalid" : "errorGeneric")); return; }
      setOpen(false); setName("");
      router.refresh();
    });
  return (
    <form action={submit} aria-labelledby="add-envelope-title" className="flex flex-col gap-4 rounded-card bg-surface p-5">
      <h2 id="add-envelope-title" className="font-extrabold">{t("title")}</h2>
      <label htmlFor="envelope-name" className="flex flex-col gap-2 text-sm font-semibold">
        {t("name")}
        <input id="envelope-name" value={name} onChange={(e) => setName(e.target.value)} maxLength={40} required autoComplete="off"
          placeholder={t("namePlaceholder")} className={input} />
      </label>
      <fieldset className="flex flex-col gap-2">
        <legend className="mb-2 text-sm font-semibold">{t("kind")}</legend>
        {(["spending", "goal"] as const).map((k) => (
          <label key={k} className="flex min-h-11 items-start gap-3 rounded-input border border-line p-3 text-sm has-checked:border-primary">
            <input type="radio" name="envelope-kind" value={k} checked={kind === k} onChange={() => setKind(k)} className="mt-0.5 accent-primary" />
            <span className="flex flex-col gap-0.5">
              <span className="font-semibold">{t(`kind_${k}`)}</span>
              <span className="text-muted">{t(`kindHelp_${k}`)}</span>
            </span>
          </label>
        ))}
      </fieldset>
      {error && <p role="alert" className="text-sm text-danger">{error}</p>}
      <div className="flex gap-2">
        <button type="button" onClick={() => { setOpen(false); setError(null); }} disabled={pending} className={secondary}>{t("cancel")}</button>
        <button type="submit" disabled={pending || !name.trim()} className={primary}>{t("save")}</button>
      </div>
    </form>
  );
}
