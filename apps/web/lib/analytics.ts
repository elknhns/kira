import type { BeforeSendEvent } from "@vercel/analytics/next";

/** Buang query string dan hash sebelum dikirim ke analytics: URL simulator berisi angka pengunjung (nuqs). */
export function stripQuery(event: BeforeSendEvent): BeforeSendEvent {
  const url = new URL(event.url);
  url.search = "";
  url.hash = "";
  return { ...event, url: url.toString() };
}
