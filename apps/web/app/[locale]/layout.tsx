import type { Metadata } from "next";
import localFont from "next/font/local";
import { locale } from "next/root-params";
import { hasLocale, NextIntlClientProvider } from "next-intl";
import { getTranslations } from "next-intl/server";
import { notFound } from "next/navigation";
import { routing } from "@/i18n/routing";
import { THEME_SCRIPT } from "@/components/theme/theme";
import { PageViews } from "@/components/analytics/PageViews";
import "../globals.css";

// Di-host sendiri (OFL, lihat app/fonts/PlusJakartaSans-OFL.txt): tidak bergantung pada Google Fonts saat build.
const jakarta = localFont({
  src: "../fonts/PlusJakartaSans-Variable.woff2",
  variable: "--font-jakarta",
  weight: "200 800",
  display: "swap",
});

export function generateStaticParams() {
  return routing.locales.map((l) => ({ locale: l }));
}

export async function generateMetadata(): Promise<Metadata> {
  const t = await getTranslations("Meta");
  return { title: t("title"), description: t("description"), icons: { icon: "/kira-icon.svg" } };
}

export default async function RootLayout({ children }: LayoutProps<"/[locale]">) {
  const current = await locale();
  if (!hasLocale(routing.locales, current)) notFound();
  return (
    // data-theme diset THEME_SCRIPT sebelum hydrate, jadi atribut <html> memang berbeda dari HTML server.
    <html lang={current} className={`${jakarta.variable} h-full antialiased`} suppressHydrationWarning>
      <head>
        <script dangerouslySetInnerHTML={{ __html: THEME_SCRIPT }} />
      </head>
      <body className="min-h-full font-sans">
        <NextIntlClientProvider>{children}</NextIntlClientProvider>
        <PageViews />
      </body>
    </html>
  );
}
