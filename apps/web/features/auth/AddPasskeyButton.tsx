"use client";

import { useEffect, useState, useTransition } from "react";
import { useTranslations } from "next-intl";
import { loadAuthClient } from "@/lib/auth/lazy-client";

type Status = "idle" | "added" | "failed";

/**
 * Daftarkan passkey (Face ID, sidik jari, kunci keamanan) ke akun yang sedang masuk.
 * Setelah itu "Masuk dengan passkey" di /login bisa dipakai tanpa kata sandi.
 */
export function AddPasskeyButton({ className = "" }: { className?: string }) {
  const t = useTranslations("Auth");
  const [status, setStatus] = useState<Status>("idle");
  const [pending, start] = useTransition();

  // Muat lebih dulu (tombol ini hanya ada untuk user yang masuk): browser mensyaratkan dialog passkey
  // terbuka tak lama setelah klik, jadi jangan menunggu unduhan di dalam klik.
  useEffect(() => void loadAuthClient().catch(() => undefined), []);

  const add = () =>
    start(async () => {
      // Batal di dialog sistem juga berakhir di sini sebagai error: pesannya netral, bukan "gagal".
      const { error } = await (await loadAuthClient()).passkey.addPasskey();
      setStatus(error ? "failed" : "added");
    });

  return (
    <div className={`flex flex-col gap-1 ${className}`}>
      <button type="button" onClick={add} disabled={pending}
        className="flex min-h-11 w-fit items-center text-sm font-bold text-primary hover:underline disabled:opacity-50">
        {pending ? t("passkeyAdding") : t("passkeyAdd")}
      </button>
      {status !== "idle" && (
        <p role="status" className={`text-xs ${status === "added" ? "text-muted" : "text-danger"}`}>
          {t(status === "added" ? "passkeyAdded" : "passkeyFailed")}
        </p>
      )}
    </div>
  );
}
