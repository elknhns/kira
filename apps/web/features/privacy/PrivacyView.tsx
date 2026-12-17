import Image from "next/image";
import { getTranslations } from "next-intl/server";
import { Link } from "@/i18n/navigation";
import { ChevronLeftIcon, WhatsAppIcon } from "@/components/icons";
import { OWNER_NAME, whatsappUrl } from "@/lib/contact";

type Section = { title: string; body?: string; items?: string[]; note?: string };

/**
 * Kebijakan privasi (UU PDP). Isinya harus cocok dengan kode: kalau data yang disimpan,
 * pemroses pihak ketiga, atau perilaku hapus akun berubah, perbarui teks "Privacy" di messages
 * beserta tanggal berlakunya.
 */
export async function PrivacyView() {
  const t = await getTranslations("Privacy");
  const sections = t.raw("sections") as Section[];
  return (
    <main className="mx-auto flex w-full max-w-2xl flex-col gap-8 px-5 py-8 sm:py-12">
      <Link href="/" className="-ml-2 flex min-h-11 w-fit items-center gap-1 rounded-full px-2 text-sm font-bold text-primary">
        <ChevronLeftIcon width={18} height={18} />
        {t("back")}
      </Link>
      <header className="flex flex-col gap-3">
        <Image src="/kira-wordmark.svg" alt="Kira" width={62} height={32} className="dark:hidden" />
        <Image src="/kira-wordmark-white.svg" alt="Kira" width={62} height={32} className="hidden dark:block" />
        <h1 className="text-3xl font-extrabold tracking-tight">{t("title")}</h1>
        <p className="text-sm text-muted">{t("updated")}</p>
        <p className="leading-relaxed">{t("intro")}</p>
      </header>
      {sections.map((s, i) => (
        <section key={s.title} aria-labelledby={`privacy-${i}`} className="flex flex-col gap-3">
          <h2 id={`privacy-${i}`} className="text-lg font-extrabold">{s.title}</h2>
          {s.body && <p className="leading-relaxed">{s.body.replace("{owner}", OWNER_NAME)}</p>}
          {s.items && (
            <ul className="flex list-disc flex-col gap-2 pl-5 leading-relaxed">
              {s.items.map((item) => <li key={item}>{item}</li>)}
            </ul>
          )}
          {s.note && <p className="rounded-input bg-surface p-3 text-sm">{s.note}</p>}
          {i === 0 && (
            <a href={whatsappUrl(t("contactMessage"))} target="_blank" rel="noopener noreferrer"
              className="flex min-h-11 w-fit items-center gap-2 rounded-full bg-primary px-5 text-sm font-bold text-on-primary hover:bg-primary/90">
              <WhatsAppIcon width={20} height={20} />
              {t("contactCta")}
            </a>
          )}
        </section>
      ))}
      <Link href="/settings" className="flex min-h-11 w-fit items-center text-sm font-bold text-primary hover:underline">
        {t("settingsCta")}
      </Link>
    </main>
  );
}
