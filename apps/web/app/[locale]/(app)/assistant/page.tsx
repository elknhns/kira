import { getTranslations } from "next-intl/server";
import { ComingSoon } from "@/components/ui/ComingSoon";

export default async function Page() {
  const t = await getTranslations("Nav");
  return <ComingSoon page={t("kira")} week={5} />;
}
