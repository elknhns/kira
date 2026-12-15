import { getSession } from "@/lib/auth/session";
import { QuickAdd } from "./QuickAdd";

/** Tombol + hanya untuk user bersesi: demo hanya-baca, jadi tidak ditawari mencatat. */
export async function QuickAddSlot() {
  return (await getSession()) ? <QuickAdd /> : null;
}
