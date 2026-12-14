"use client";

import { createParser, parseAsArrayOf, parseAsFloat, parseAsInteger, parseAsStringLiteral, throttle, useQueryStates } from "nuqs";
import { RISKS, SCENARIOS } from "./scenarios";

const parseAsMonth = createParser({
  parse: (v) => (/^\d{4}-(0[1-9]|1[0-2])$/.test(v) ? v : null),
  serialize: (v: string) => v,
});

export const VIEWS = ["nominal", "real"] as const;
export type View = (typeof VIEWS)[number];

/**
 * Parameter simulator di URL (bisa dibagikan): ?saving=6500000&return=6&inflation=2.5&scenario=kpr,dip&view=real&risk=high
 * Persen ditulis sebagai angka persen supaya URL mudah dibaca. State React berubah seketika saat
 * slider digeser; URL diperbarui paling sering tiap 200 ms.
 */
export function useSimParams() {
  return useQueryStates(
    {
      saving: parseAsInteger,
      return: parseAsFloat,
      inflation: parseAsFloat,
      scenario: parseAsArrayOf(parseAsStringLiteral(SCENARIOS)).withDefault([]),
      view: parseAsStringLiteral(VIEWS).withDefault("nominal"),
      risk: parseAsStringLiteral(RISKS).withDefault("mid"),
      // Pengganti preset skenario (dipakai tautan "Buka di Simulator" dari Kira).
      wedding_month: parseAsMonth,
      wedding_cost: parseAsInteger,
      parents_monthly: parseAsInteger,
    },
    { history: "replace", shallow: true, clearOnDefault: true, limitUrlUpdates: throttle(200) },
  );
}
