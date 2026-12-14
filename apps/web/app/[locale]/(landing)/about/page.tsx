import type { Metadata } from "next";
import { getTranslations } from "next-intl/server";
import { AboutView } from "@/features/about/AboutView";

// Halaman pitch di luar AppShell: lebar penuh, tanpa sidebar dan navigasi bawah.
export async function generateMetadata(): Promise<Metadata> {
  const t = await getTranslations("About");
  return { title: t("metaTitle"), description: t("metaDescription") };
}

export default function AboutPage() {
  return <AboutView />;
}
