"use client";

import { Analytics } from "@vercel/analytics/next";
import { stripQuery } from "@/lib/analytics";

/** Vercel Web Analytics: tanpa cookie, tanpa identitas lintas hari (sinyal validasi PoC, PLAN §8). */
export function PageViews() {
  return <Analytics beforeSend={stripQuery} />;
}
