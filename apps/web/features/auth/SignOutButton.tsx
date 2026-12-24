"use client";

import { useTranslations } from "next-intl";
import { useRouter } from "@/i18n/navigation";
import { loadAuthClient } from "@/lib/auth/lazy-client";

export function SignOutButton() {
  const t = useTranslations("Auth");
  const router = useRouter();
  const signOut = async () => {
    await (await loadAuthClient()).signOut();
    router.refresh(); // kembali ke data demo
  };
  return (
    <button type="button" onClick={signOut} className="flex min-h-11 items-center text-sm font-bold text-primary hover:underline">
      {t("signOut")}
    </button>
  );
}
