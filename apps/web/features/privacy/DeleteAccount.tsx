"use client";

import { useId, useRef, useState, useTransition } from "react";
import { useTranslations } from "next-intl";
import { useRouter } from "@/i18n/navigation";
import { authClient } from "@/lib/auth/client";
import { deleteAccount } from "./actions";

/**
 * Hapus akun: dialog dengan konfirmasi ketik kata (HAPUS / DELETE) supaya tidak terhapus karena
 * salah klik. Setelah berhasil, cookie sesi dibersihkan dan user kembali ke Beranda mode demo.
 */
export function DeleteAccount() {
  const t = useTranslations("Settings");
  const router = useRouter();
  const dialog = useRef<HTMLDialogElement>(null);
  const titleId = useId();
  const [typed, setTyped] = useState("");
  const [error, setError] = useState<string | null>(null);
  const [pending, start] = useTransition();
  const word = t("deleteWord");
  const confirmed = typed.trim().toUpperCase() === word;

  const open = () => {
    setTyped("");
    setError(null);
    dialog.current?.showModal();
  };
  const submit = (e: React.FormEvent) => {
    e.preventDefault();
    if (!confirmed || pending) return;
    start(async () => {
      const res = await deleteAccount();
      if (!res.ok) {
        setError(res.code);
        return;
      }
      // Sesinya sudah tidak ada di database; signOut hanya membersihkan cookie dan boleh gagal.
      await authClient.signOut().catch(() => undefined);
      dialog.current?.close();
      router.replace("/");
      router.refresh();
    });
  };

  return (
    <>
      <button type="button" onClick={open}
        className="min-h-11 self-start rounded-full border border-danger bg-danger-bg px-5 text-sm font-bold text-danger hover:opacity-90">
        {t("deleteOpen")}
      </button>
      <dialog ref={dialog} aria-labelledby={titleId}
        className="m-auto w-[min(28rem,calc(100vw-2rem))] rounded-card bg-surface p-5 text-text shadow-xl backdrop:bg-black/50">
        <form onSubmit={submit} className="flex flex-col gap-4">
          <h2 id={titleId} className="text-lg font-extrabold">{t("deleteTitle")}</h2>
          <p className="text-sm">{t("deleteWarning")}</p>
          <ul className="list-disc pl-5 text-sm text-muted">
            <li>{t("deleteItemData")}</li>
            <li>{t("deleteItemLogin")}</li>
            <li>{t("deleteItemAi")}</li>
          </ul>
          <label className="flex flex-col gap-2 text-sm font-semibold">
            {t("deleteConfirmLabel", { word })}
            <input value={typed} onChange={(e) => setTyped(e.target.value)} autoComplete="off" autoCapitalize="characters"
              spellCheck={false}
              className="min-h-11 rounded-input border border-line bg-bg px-3 text-base font-normal text-text md:text-sm" />
          </label>
          {error && <p role="alert" className="text-sm text-danger">{t("deleteError")}</p>}
          <div className="flex justify-end gap-2">
            <button type="button" onClick={() => dialog.current?.close()}
              className="min-h-11 rounded-full px-4 text-sm font-semibold text-muted hover:text-text">
              {t("cancel")}
            </button>
            <button type="submit" disabled={!confirmed || pending} aria-disabled={!confirmed || pending}
              className="min-h-11 rounded-full border border-danger bg-danger-bg px-5 text-sm font-bold text-danger disabled:opacity-50">
              {pending ? t("deleting") : t("deleteSubmit")}
            </button>
          </div>
        </form>
      </dialog>
    </>
  );
}
