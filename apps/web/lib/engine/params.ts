"use client";

import { parseAsArrayOf, parseAsFloat, parseAsInteger, parseAsStringLiteral, throttle, useQueryStates } from "nuqs";
import { SCENARIOS } from "./scenarios";

export const VIEWS = ["nominal", "real"] as const;
export type View = (typeof VIEWS)[number];

/**
 * Parameter simulator di URL (bisa dibagikan): ?saving=6500000&return=6&inflation=2.5&scenario=kpr,dip&view=real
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
    },
    { history: "replace", shallow: true, clearOnDefault: true, limitUrlUpdates: throttle(200) },
  );
}
