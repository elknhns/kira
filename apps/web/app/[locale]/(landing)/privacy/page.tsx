import type { Metadata } from "next";
import { getTranslations } from "next-intl/server";
import { PrivacyView } from "@/features/privacy/PrivacyView";

// Di luar AppShell (seperti Tentang): bisa dibaca sebelum daftar, tanpa sidebar.
export async function generateMetadata(): Promise<Metadata> {
  const t = await getTranslations("Privacy");
  return { title: t("metaTitle"), description: t("metaDescription") };
}

export default function PrivacyPage() {
  return <PrivacyView />;
}
