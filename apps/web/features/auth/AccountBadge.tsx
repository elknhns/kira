import { getTranslations } from "next-intl/server";
import { Link } from "@/i18n/navigation";
import { getSession } from "@/lib/auth/session";
import { AddPasskeyButton } from "./AddPasskeyButton";
import { SignOutButton } from "./SignOutButton";

/**
 * Tanpa sesi: badge "Demo" + tautan Masuk. Dengan sesi: nama user + Keluar
 * (+ Tambah passkey & Pengaturan di sidebar; di HP lewat AccountFooter karena header sempit).
 * Membaca cookie, jadi selalu dirender di dalam <Suspense> (kerangka tetap prerender).
 */
export async function AccountBadge({ compact = false }: { compact?: boolean }) {
  const [session, t, ts] = await Promise.all([getSession(), getTranslations("Header"), getTranslations("Settings")]);
  if (!session) {
    return (
      <span className="flex items-center gap-2">
        <span title={t("demo")} className="rounded-input bg-warn-bg px-2 py-1 text-[11px] font-bold text-warn-fg md:px-2.5 md:py-1.5 md:text-xs">
          {t("demoShort")}
        </span>
        {/* Tanpa prefetch: halaman login membawa klien auth (~17 KB) ke setiap halaman demo. */}
        <Link href="/login" prefetch={false} className="flex min-h-11 items-center text-sm font-bold text-primary hover:underline">{t("signIn")}</Link>
      </span>
    );
  }
  if (compact) return <SignOutButton />;
  return (
    <div className="flex min-w-0 flex-col">
      <span className="flex min-w-0 items-center gap-2">
        <span className="truncate text-sm font-semibold">{session.user.name}</span>
        <SignOutButton />
      </span>
      <AddPasskeyButton />
      <SettingsLink label={ts("link")} />
    </div>
  );
}

/** Footer HP: Tambah passkey + Pengaturan untuk user yang masuk (sidebar tidak ada di < 768 px). */
export async function AccountFooter() {
  const [session, ts] = await Promise.all([getSession(), getTranslations("Settings")]);
  if (!session) return null;
  return (
    <div className="flex flex-col items-center">
      <AddPasskeyButton className="items-center" />
      <SettingsLink label={ts("link")} />
    </div>
  );
}

function SettingsLink({ label }: { label: string }) {
  return (
    <Link href="/settings" className="flex min-h-11 items-center text-sm font-semibold text-primary hover:underline">
      {label}
    </Link>
  );
}
