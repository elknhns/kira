import { Suspense } from "react";
import type { Metadata } from "next";
import { getTranslations } from "next-intl/server";
import { AuthView } from "@/features/auth/AuthView";

export async function generateMetadata(): Promise<Metadata> {
  const t = await getTranslations("Auth");
  return { title: t("metaTitle"), robots: { index: false } };
}

export default function LoginPage() {
  // Suspense: AuthView membaca ?error= dari callback OAuth.
  return (
    <Suspense>
      <AuthView googleEnabled={Boolean(process.env.GOOGLE_CLIENT_ID)} />
    </Suspense>
  );
}
