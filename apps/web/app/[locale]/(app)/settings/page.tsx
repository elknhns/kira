import { Suspense } from "react";
import type { Metadata } from "next";
import { getTranslations } from "next-intl/server";
import { Link } from "@/i18n/navigation";
import { Card, PageTitle, SectionTitle } from "@/components/ui/Card";
import { getSession } from "@/lib/auth/session";
import { DeleteAccount } from "@/features/privacy/DeleteAccount";

export async function generateMetadata(): Promise<Metadata> {
  return { title: (await getTranslations("Settings"))("title") };
}

export default async function SettingsPage() {
  const t = await getTranslations("Settings");
  return (
    <>
      <PageTitle>{t("title")}</PageTitle>
      <Suspense fallback={<div aria-hidden className="h-72 animate-pulse rounded-card bg-surface" />}>
        <Privacy />
      </Suspense>
    </>
  );
}

/** Data & privasi (UU PDP): hanya untuk user bersesi; demo tidak punya data sendiri. */
async function Privacy() {
  const [t, session] = await Promise.all([getTranslations("Settings"), getSession()]);
  if (!session) {
    return (
      <Card className="flex flex-col gap-3">
        <SectionTitle>{t("privacyTitle")}</SectionTitle>
        <p className="text-sm text-muted">{t("demoNote")}</p>
        <Link href="/login" className="flex min-h-11 w-fit items-center text-sm font-bold text-primary hover:underline">
          {t("signIn")}
        </Link>
      </Card>
    );
  }
  return (
    <>
      <Card className="flex flex-col gap-3">
        <SectionTitle>{t("exportTitle")}</SectionTitle>
        <p className="text-sm text-muted">{t("exportBody")}</p>
        {/* Tautan biasa (bukan Link next-intl): rute API tanpa awalan bahasa, dan browser yang mengunduh. */}
        <a href="/api/me/export" download
          className="flex min-h-11 w-fit items-center rounded-full bg-primary px-5 text-sm font-bold text-on-primary hover:bg-primary/90">
          {t("exportButton")}
        </a>
      </Card>
      <Card className="flex flex-col gap-3">
        <SectionTitle>{t("deleteSection")}</SectionTitle>
        <p className="text-sm text-muted">{t("deleteBody")}</p>
        <DeleteAccount />
      </Card>
      <Link href="/privacy" className="flex min-h-11 w-fit items-center text-sm font-bold text-primary hover:underline">
        {t("privacyPolicy")}
      </Link>
    </>
  );
}
