import { getTranslations } from "next-intl/server";
import { Link } from "@/i18n/navigation";
import { Card, PageTitle } from "./Card";

export async function ComingSoon({ page, week }: { page: string; week: number }) {
  const t = await getTranslations("ComingSoon");
  return (
    <>
      <PageTitle>{page}</PageTitle>
      <Card className="flex flex-col items-start gap-3">
        <h2 className="font-extrabold">{t("title")}</h2>
        <p className="text-sm leading-relaxed text-muted">{t("body", { page, week })}</p>
        <Link href="/" className="flex min-h-11 items-center rounded-full bg-primary px-4 text-sm font-bold text-white">{t("home")}</Link>
      </Card>
    </>
  );
}
