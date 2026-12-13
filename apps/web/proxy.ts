import createMiddleware from "next-intl/middleware";
import { routing } from "./i18n/routing";

// Arahkan "/" ke "/id" atau "/en" sesuai bahasa browser.
export default createMiddleware(routing);

export const config = {
  matcher: "/((?!api|_next|_vercel|.*\\..*).*)",
};
