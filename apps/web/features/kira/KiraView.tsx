"use client";

import { useEffect, useRef, useState, useSyncExternalStore } from "react";
import { CONSENT_KEY } from "./consent";
import { useChat } from "@ai-sdk/react";
import { DefaultChatTransport } from "ai";
import { useTranslations } from "next-intl";
import { Link } from "@/i18n/navigation";
import { Card, PageTitle } from "@/components/ui/Card";
import type { AppLocale } from "@/lib/money";
import { BudgetCard, CashflowCard, DebtsCard, GoalsCard, MarketCard, NetWorthCard, ProjectionCard, HealthCard, MonteCarloCard } from "./ToolCards";
import { CHAT_ERRORS, MAX_INPUT_CHARS, type ChatError, type KiraUIMessage } from "./types";

// Halaman asisten Kira (TD §10.5): persetujuan → prompt awal / ketik → jawaban + kartu.
// Percakapan hanya ada di memori tab ini; tidak disimpan di server.

const STARTERS = ["starterHouse", "starterWedding", "starterChance", "starterHealth", "starterRatio"] as const;

function subscribe(cb: () => void) {
  window.addEventListener("storage", cb);
  return () => window.removeEventListener("storage", cb);
}

/** Persetujuan disimpan di localStorage (per perangkat); null = belum diketahui (render server). */
function useConsent(): [boolean | null, () => void] {
  const value = useSyncExternalStore(subscribe, () => localStorage.getItem(CONSENT_KEY) === "yes", () => null);
  const accept = () => {
    localStorage.setItem(CONSENT_KEY, "yes");
    window.dispatchEvent(new StorageEvent("storage", { key: CONSENT_KEY }));
  };
  return [value, accept];
}

export function KiraView({ locale }: { locale: AppLocale }) {
  const t = useTranslations("Kira");
  const [consent, accept] = useConsent();
  return (
    <div className="flex flex-col gap-5">
      <header className="flex flex-col gap-1">
        <PageTitle>{t("title")}</PageTitle>
        <p className="text-sm text-muted">{t("subtitle")}</p>
      </header>
      {/* Render server: kartu persetujuan langsung tampil (LCP cepat untuk pengunjung baru); yang sudah
          setuju disembunyikan CSS lewat data-ai-consent sampai hydrate menampilkan chat. */}
      {consent ? <Chat locale={locale} /> : <Consent onAccept={accept} pending={consent === null} />}
    </div>
  );
}

function Consent({ onAccept, pending }: { onAccept: () => void; pending: boolean }) {
  const t = useTranslations("Kira");
  const tp = useTranslations("Privacy");
  return (
    <Card aria-labelledby="consent-title" className={`flex flex-col gap-4 ${pending ? "ai-consent-pending" : ""}`}>
      <h2 id="consent-title" className="font-extrabold">{t("consentTitle")}</h2>
      <ul className="flex list-disc flex-col gap-2 pl-5 text-sm leading-relaxed">
        <li>{t("consentData")}</li>
        <li>{t("consentModel")}</li>
        <li>{t("consentStorage")}</li>
        <li>{t("consentAdvice")}</li>
      </ul>
      <Link href="/privacy" className="w-fit text-sm font-semibold text-primary hover:underline">{tp("privacyLink")}</Link>
      <button type="button" onClick={onAccept} className="flex min-h-11 w-fit items-center rounded-full bg-primary px-5 text-sm font-bold text-on-primary">
        {t("consentAccept")}
      </button>
    </Card>
  );
}

function errorCode(error: Error | undefined): ChatError | null {
  if (!error) return null;
  const msg = error.message.trim();
  return (CHAT_ERRORS as readonly string[]).includes(msg) ? (msg as ChatError) : "AI_UNAVAILABLE";
}

function Chat({ locale }: { locale: AppLocale }) {
  const t = useTranslations("Kira");
  const [input, setInput] = useState("");
  const { messages, sendMessage, status, stop, error, setMessages, clearError } = useChat<KiraUIMessage>({
    transport: new DefaultChatTransport({ api: "/api/chat", body: { locale, consent: true } }),
  });
  const busy = status === "submitted" || status === "streaming";
  const code = errorCode(error);
  const remaining = [...messages].reverse().find((m) => m.metadata?.remaining !== undefined)?.metadata?.remaining;
  const endRef = useRef<HTMLDivElement>(null);

  useEffect(() => {
    endRef.current?.scrollIntoView({ block: "end", behavior: "smooth" });
  }, [messages.length, status]);

  const send = (text: string) => {
    const clean = text.trim().slice(0, MAX_INPUT_CHARS);
    if (!clean || busy) return;
    clearError();
    void sendMessage({ text: clean });
    setInput("");
  };

  return (
    <>
      {messages.length === 0 && (
        <Card aria-labelledby="starters-title" className="flex flex-col gap-3">
          <h2 id="starters-title" className="font-extrabold">{t("startersTitle")}</h2>
          <div className="flex flex-wrap gap-2">
            {STARTERS.map((k) => (
              <button key={k} type="button" onClick={() => send(t(k))}
                className="min-h-11 rounded-full border border-line bg-bg px-4 text-left text-sm font-semibold hover:border-primary">
                {t(k)}
              </button>
            ))}
          </div>
        </Card>
      )}

      <div className="flex flex-col gap-4" aria-label={t("conversation")} role="log">
        {messages.map((m) => (m.role === "user" ? <UserBubble key={m.id} message={m} /> : <Answer key={m.id} message={m} locale={locale} />))}
        {status === "submitted" && <p className="text-sm text-muted">{t("thinking")}</p>}
        {code && (
          <p role="alert" className="rounded-input bg-danger-bg p-3 text-sm text-danger">{t(`error_${code}`)}</p>
        )}
        <div ref={endRef} />
      </div>
      <p aria-live="polite" className="sr-only">{status === "streaming" ? t("answering") : status === "ready" && messages.length ? t("answered") : ""}</p>

      {/* before: menutup celah antara composer dan navigasi bawah (bottom-24 = 96 px, nav ±64 px)
          supaya isi chat yang di-scroll tidak terlihat. Di wrapper, bukan di form: lapisan -z-10
          di dalam form sendiri akan tergambar di atas latar form. */}
      <div className="sticky bottom-24 z-10 before:pointer-events-none before:absolute before:-inset-x-4 before:top-1/2 before:-bottom-24 before:-z-10 before:bg-bg md:bottom-4 md:before:-bottom-4">
      <form
        onSubmit={(e) => { e.preventDefault(); send(input); }}
        className="flex flex-col gap-2 rounded-card border border-line bg-surface p-3 shadow-lg"
      >
        <label htmlFor="kira-input" className="sr-only">{t("inputLabel")}</label>
        <div className="flex items-end gap-2">
          <textarea id="kira-input" rows={1} value={input} maxLength={MAX_INPUT_CHARS} placeholder={t("placeholder")}
            onChange={(e) => setInput(e.target.value)}
            onKeyDown={(e) => { if (e.key === "Enter" && !e.shiftKey && !e.nativeEvent.isComposing) { e.preventDefault(); send(input); } }}
            className="max-h-40 min-h-11 flex-1 resize-none rounded-input border border-line bg-bg px-3 py-2.5 text-base md:text-sm" />
          {busy ? (
            <button type="button" onClick={() => void stop()} className="min-h-11 rounded-full border border-line px-4 text-sm font-bold">{t("stop")}</button>
          ) : (
            <button type="submit" disabled={!input.trim()} className="min-h-11 rounded-full bg-primary px-4 text-sm font-bold text-on-primary disabled:opacity-40">{t("send")}</button>
          )}
        </div>
        <div className="flex items-center justify-between gap-3 px-1 text-xs text-muted">
          <span>{remaining !== undefined ? t("remaining", { n: remaining }) : t("disclaimerShort")}</span>
          {messages.length > 0 && !busy && (
            <button type="button" onClick={() => { setMessages([]); clearError(); }} className="min-h-9 font-bold text-primary">{t("clear")}</button>
          )}
        </div>
      </form>
      </div>
    </>
  );
}

function UserBubble({ message }: { message: KiraUIMessage }) {
  const text = message.parts.map((p) => (p.type === "text" ? p.text : "")).join("");
  return <p className="max-w-[85%] self-end whitespace-pre-line rounded-card rounded-br-sm bg-primary px-4 py-2.5 text-sm text-on-primary">{text}</p>;
}

function Answer({ message, locale }: { message: KiraUIMessage; locale: AppLocale }) {
  const t = useTranslations("Kira");
  return (
    <article className="flex flex-col gap-3 rounded-card bg-surface p-4" aria-label={t("answerLabel")}>
      {message.parts.map((part, i) => {
        switch (part.type) {
          case "text":
            return part.text.trim() ? <p key={i} className="whitespace-pre-line text-sm leading-relaxed">{withBold(part.text.trim())}</p> : null;
          case "data-check":
            return (
              <p key={i} role="note" className="rounded-input bg-warn-bg p-3 text-xs text-warn-fg">
                {t("unverified", { numbers: part.data.unverified.join(", ") })}
              </p>
            );
          default:
            if (part.type.startsWith("tool-")) return <ToolPart key={i} part={part as ToolPartOf} locale={locale} />;
            return null;
        }
      })}
      <p className="text-[11px] text-muted">{t("disclaimerShort")}</p>
    </article>
  );
}

type ToolPartOf = Extract<KiraUIMessage["parts"][number], { type: `tool-${string}` }>;

function ToolPart({ part, locale }: { part: ToolPartOf; locale: AppLocale }) {
  const t = useTranslations("Kira");
  const name = part.type.slice(5) as keyof typeof LOADING;
  if (part.state === "output-error") return <p className="text-xs text-danger">{t("toolError")}</p>;
  if (part.state !== "output-available") {
    return <p aria-busy className="animate-pulse rounded-input bg-bg p-3 text-xs text-muted">{t(LOADING[name] ?? "loadingData")}</p>;
  }
  switch (part.type) {
    case "tool-get_net_worth": return <NetWorthCard view={part.output.view} locale={locale} />;
    case "tool-get_cashflow": return <CashflowCard view={part.output.view} locale={locale} />;
    case "tool-list_goals": return <GoalsCard view={part.output.view} locale={locale} />;
    case "tool-get_debts_and_limits": return <DebtsCard view={part.output.view} locale={locale} />;
    case "tool-get_budget_status": return <BudgetCard view={part.output.view} locale={locale} />;
    case "tool-get_market_snapshot": return <MarketCard view={part.output.view} locale={locale} />;
    case "tool-run_projection": return <ProjectionCard view={part.output.view} locale={locale} />;
    case "tool-get_financial_health": return <HealthCard view={part.output.view} locale={locale} />;
    case "tool-run_monte_carlo": return <MonteCarloCard view={part.output.view} locale={locale} />;
    default: return null;
  }
}

const LOADING = {
  get_net_worth: "loadingNetWorth",
  get_cashflow: "loadingCashflow",
  list_goals: "loadingGoals",
  get_debts_and_limits: "loadingDebts",
  get_budget_status: "loadingBudget",
  get_market_snapshot: "loadingMarket",
  run_projection: "loadingProjection",
  get_financial_health: "loadingHealth",
  run_monte_carlo: "loadingMonteCarlo",
} as const;

/** Satu-satunya markdown yang dirender: **tebal**. Sisanya teks biasa (tanpa HTML dari model). */
function withBold(text: string) {
  return text.split(/\*\*(.+?)\*\*/g).map((chunk, i) => (i % 2 ? <strong key={i} className="font-semibold">{chunk}</strong> : chunk));
}
