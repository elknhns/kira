"use client";

import { useState, useTransition } from "react";
import Image from "next/image";
import { useSearchParams } from "next/navigation";
import { useLocale, useTranslations } from "next-intl";
import { Link, useRouter } from "@/i18n/navigation";
import { authClient } from "@/lib/auth/client";
import { acceptInvite } from "./actions";

type Mode = "signin" | "signup";

const input = "min-h-11 rounded-input border border-line bg-bg px-3 text-base font-normal text-text md:text-sm";
const primary = "min-h-11 rounded-full bg-primary px-5 text-sm font-bold text-on-primary hover:bg-primary/90 disabled:opacity-50";
const secondary = "min-h-11 rounded-full border border-line px-5 text-sm font-bold text-text hover:bg-bg disabled:opacity-50";

/**
 * Masuk / Daftar untuk beta tertutup. Daftar = kode undangan dulu (server action memasang
 * cookie), lalu email+password atau Google. Passkey hanya untuk masuk: ditambahkan setelah punya akun.
 */
export function AuthView({ googleEnabled }: { googleEnabled: boolean }) {
  const t = useTranslations("Auth");
  const tp = useTranslations("Privacy");
  const locale = useLocale();
  const router = useRouter();
  const [mode, setMode] = useState<Mode>("signin");
  const [invited, setInvited] = useState(false);
  // Callback Google yang ditolak (mis. tanpa kode undangan) kembali ke sini dengan ?error=.
  const oauthError = useSearchParams().get("error");
  const [error, setError] = useState<string | null>(oauthError ? t("error.invite") : null);
  const [pending, start] = useTransition();

  const home = `/${locale}`;
  const fail = (e: { code?: string } | object) => setError("code" in e && e.code === "INVITE_REQUIRED" ? t("error.invite") : t("error.generic"));
  const done = () => { router.replace("/"); router.refresh(); };

  const onInvite = (form: FormData) =>
    start(async () => {
      setError(null);
      if ((await acceptInvite(String(form.get("code") ?? ""))) === "ok") setInvited(true);
      else setError(t("error.inviteInvalid"));
    });

  const onEmail = (form: FormData) =>
    start(async () => {
      setError(null);
      const email = String(form.get("email") ?? "");
      const password = String(form.get("password") ?? "");
      const { error: e } =
        mode === "signup"
          ? await authClient.signUp.email({ email, password, name: String(form.get("name") ?? "") })
          : await authClient.signIn.email({ email, password });
      if (e) fail(e); else done();
    });

  const onGoogle = () =>
    start(async () => {
      setError(null);
      const { error: e } = await authClient.signIn.social({ provider: "google", callbackURL: home, errorCallbackURL: `${home}/login` });
      if (e) fail(e);
    });

  const onPasskey = () =>
    start(async () => {
      setError(null);
      const { error: e } = await authClient.signIn.passkey();
      // Batal di dialog sistem atau belum ada passkey di perangkat ini: bukan soal email/kata sandi.
      if (e) setError(t("error.passkey")); else done();
    });

  const switchMode = (m: Mode) => { setMode(m); setError(null); };
  const showCodeStep = mode === "signup" && !invited;

  return (
    <main className="mx-auto flex min-h-dvh w-full max-w-sm flex-col justify-center gap-6 px-4 py-10">
      <Link href="/" className="flex items-center gap-2 self-center">
        <Image src="/kira-icon.svg" alt="" width={40} height={40} priority />
        <Image src="/kira-wordmark.svg" alt="Kira" width={62} height={32} className="dark:hidden" />
        <Image src="/kira-wordmark-white.svg" alt="Kira" width={62} height={32} className="hidden dark:block" />
      </Link>

      <div role="tablist" aria-label={t("modeLabel")} className="grid grid-cols-2 gap-1 rounded-full bg-surface p-1">
        {(["signin", "signup"] as const).map((m) => (
          <button key={m} role="tab" type="button" aria-selected={mode === m} onClick={() => switchMode(m)}
            className={`min-h-11 rounded-full text-sm font-bold ${mode === m ? "bg-primary text-on-primary" : "text-muted hover:text-text"}`}>
            {t(m)}
          </button>
        ))}
      </div>

      <section className="flex flex-col gap-4 rounded-card bg-surface p-5">
        <h1 className="text-xl font-extrabold">{t(showCodeStep ? "inviteTitle" : `${mode}Title`)}</h1>

        {showCodeStep ? (
          <form action={onInvite} className="flex flex-col gap-3">
            <p className="text-sm text-muted">{t("inviteHelp")}</p>
            <label className="flex flex-col gap-2 text-sm font-semibold">
              {t("inviteLabel")}
              <input name="code" required autoComplete="off" autoCapitalize="characters" spellCheck={false}
                className={`${input} font-mono uppercase tracking-wider`} />
            </label>
            <button type="submit" disabled={pending} className={primary}>{t("continue")}</button>
          </form>
        ) : (
          <>
            {googleEnabled && (
              <button type="button" onClick={onGoogle} disabled={pending} className={secondary}>{t("google")}</button>
            )}
            {mode === "signin" && (
              <button type="button" onClick={onPasskey} disabled={pending} className={secondary}>{t("passkey")}</button>
            )}
            <form action={onEmail} className="flex flex-col gap-3">
              {mode === "signup" && (
                <label className="flex flex-col gap-2 text-sm font-semibold">
                  {t("name")}
                  <input name="name" required autoComplete="name" className={input} />
                </label>
              )}
              <label className="flex flex-col gap-2 text-sm font-semibold">
                {t("email")}
                <input name="email" type="email" required autoComplete="email" className={input} />
              </label>
              <label className="flex flex-col gap-2 text-sm font-semibold">
                {t("password")}
                <input name="password" type="password" required minLength={10}
                  autoComplete={mode === "signup" ? "new-password" : "current-password webauthn"} className={input} />
              </label>
              <button type="submit" disabled={pending} className={primary}>{t(`${mode}Submit`)}</button>
            </form>
          </>
        )}

        {error && <p role="alert" className="text-sm text-danger">{error}</p>}
      </section>

      <div className="flex items-center justify-center gap-4">
        <Link href="/" className="flex min-h-11 items-center text-sm font-semibold text-primary hover:underline">{t("backToDemo")}</Link>
        <Link href="/privacy" className="flex min-h-11 items-center text-sm font-semibold text-primary hover:underline">{tp("privacyLink")}</Link>
      </div>
    </main>
  );
}
