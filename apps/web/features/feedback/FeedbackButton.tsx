"use client";

import { useId, useRef, useState, useTransition } from "react";
import { useLocale, useTranslations } from "next-intl";
import { ChatIcon, ThumbDownIcon, ThumbUpIcon } from "@/components/icons";
import { sendFeedback, type FeedbackResult } from "./actions";

const MAX = 1000;

/**
 * Tombol "Kirim masukan" + dialog (elemen <dialog> bawaan: fokus terkunci, Esc menutup).
 * Yang dikirim hanya halaman (tanpa query), bahasa, penilaian, dan pesan (modul feedback di API).
 */
export function FeedbackButton({ className = "" }: { className?: string }) {
  const t = useTranslations("Feedback");
  const locale = useLocale() as "id" | "en";
  const dialog = useRef<HTMLDialogElement>(null);
  const titleId = useId();
  const [sentiment, setSentiment] = useState<-1 | 0 | 1>(0);
  const [message, setMessage] = useState("");
  const [result, setResult] = useState<FeedbackResult | null>(null);
  const [pending, start] = useTransition();

  const open = () => {
    if (result === "sent") { setSentiment(0); setMessage(""); }
    setResult(null);
    dialog.current?.showModal();
  };
  const close = () => dialog.current?.close();
  const empty = sentiment === 0 && message.trim() === "";
  const submit = (e: React.FormEvent) => {
    e.preventDefault();
    if (empty || pending) return;
    start(async () => setResult(await sendFeedback({ page: location.pathname, locale, sentiment, message })));
  };

  return (
    <>
      <button type="button" onClick={open}
        className={`flex min-h-11 items-center gap-2 rounded-sm text-sm font-semibold text-primary hover:underline ${className}`}>
        <ChatIcon width={18} height={18} />
        {t("open")}
      </button>
      <dialog ref={dialog} aria-labelledby={titleId}
        className="m-auto w-[min(28rem,calc(100vw-2rem))] rounded-card bg-surface p-5 text-text shadow-xl backdrop:bg-black/50">
        {result === "sent" ? (
          <div className="flex flex-col gap-4">
            <h2 id={titleId} className="text-lg font-extrabold">{t("thanksTitle")}</h2>
            <p role="status" className="text-sm text-muted">{t("thanks")}</p>
            <button type="button" onClick={close} autoFocus
              className="min-h-11 self-end rounded-full bg-primary px-5 text-sm font-bold text-on-primary hover:bg-primary/90">
              {t("close")}
            </button>
          </div>
        ) : (
          <form onSubmit={submit} className="flex flex-col gap-4">
            <h2 id={titleId} className="text-lg font-extrabold">{t("title")}</h2>
            <fieldset className="flex flex-col gap-2">
              <legend className="mb-2 text-sm font-semibold">{t("helpful")}</legend>
              <div className="flex gap-2">
                {([1, -1] as const).map((v) => {
                  const Icon = v === 1 ? ThumbUpIcon : ThumbDownIcon;
                  const on = sentiment === v;
                  return (
                    <button key={v} type="button" aria-pressed={on} onClick={() => setSentiment(on ? 0 : v)}
                      className={`flex min-h-11 flex-1 items-center justify-center gap-2 rounded-input border text-sm font-semibold ${on ? "border-primary bg-primary/10 text-primary" : "border-line text-text hover:bg-bg"}`}>
                      <Icon width={18} height={18} />
                      {t(v === 1 ? "yes" : "no")}
                    </button>
                  );
                })}
              </div>
            </fieldset>
            <label className="flex flex-col gap-2 text-sm font-semibold">
              {t("messageLabel")}
              <textarea value={message} onChange={(e) => setMessage(e.target.value)} maxLength={MAX} rows={4}
                aria-describedby={`${titleId}-privacy`}
                className="resize-y rounded-input border border-line bg-bg p-3 text-base font-normal text-text md:text-sm" />
            </label>
            <p id={`${titleId}-privacy`} className="text-xs text-muted">
              {t("privacy")} <span className="tabular-nums">({message.length}/{MAX})</span>
            </p>
            {result && <p role="alert" className="text-sm text-danger">{t(`error.${result}`)}</p>}
            <div className="flex justify-end gap-2">
              <button type="button" onClick={close} className="min-h-11 rounded-full px-4 text-sm font-semibold text-muted hover:text-text">
                {t("cancel")}
              </button>
              <button type="submit" disabled={empty || pending} aria-disabled={empty || pending}
                className="min-h-11 rounded-full bg-primary px-5 text-sm font-bold text-on-primary hover:bg-primary/90 disabled:opacity-50">
                {pending ? t("sending") : t("send")}
              </button>
            </div>
          </form>
        )}
      </dialog>
    </>
  );
}
