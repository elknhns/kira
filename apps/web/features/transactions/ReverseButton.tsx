"use client";

import { useState, useTransition } from "react";
import { useTranslations } from "next-intl";
import { useRouter } from "@/i18n/navigation";
import { reverseEntry } from "./actions";
import { errorKey } from "./shared";

/** Koreksi dua langkah (ketuk, lalu konfirmasi): jurnal balik tidak bisa dibatalkan. */
export function ReverseButton({ id }: { id: string }) {
  const t = useTranslations("Txn");
  const router = useRouter();
  const [confirming, setConfirming] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [pending, start] = useTransition();

  const go = () =>
    start(async () => {
      const res = await reverseEntry(id);
      if (!res.ok) { setError(t(errorKey(res.code))); setConfirming(false); return; }
      router.refresh();
    });

  if (error) return <span role="alert" className="text-xs text-danger">{error}</span>;
  return confirming ? (
    <span className="flex gap-1">
      <button type="button" onClick={() => setConfirming(false)} disabled={pending} className="min-h-11 rounded-full px-3 text-xs font-bold text-muted">{t("cancel")}</button>
      <button type="button" onClick={go} disabled={pending} className="min-h-11 rounded-full border border-danger bg-danger-bg px-3 text-xs font-bold text-danger disabled:opacity-50">{t("reverseConfirm")}</button>
    </span>
  ) : (
    <button type="button" onClick={() => setConfirming(true)} className="min-h-11 rounded-full px-3 text-xs font-bold text-primary">{t("reverse")}</button>
  );
}
