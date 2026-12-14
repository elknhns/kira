import { getLocale, getTranslations } from "next-intl/server";
import type { Metadata } from "next";
import { KiraView } from "@/features/kira/KiraView";
import type { AppLocale } from "@/lib/money";

export async function generateMetadata(): Promise<Metadata> {
  const t = await getTranslations("Kira");
  return { title: t("metaTitle") };
}

export default async function AssistantPage() {
  const locale = (await getLocale()) as AppLocale;
  return <KiraView locale={locale} />;
}
