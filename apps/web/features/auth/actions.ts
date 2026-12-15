"use server";

import { cookies } from "next/headers";
import { INVITE_COOKIE, isInviteUsable, normalizeInvite } from "@/lib/auth/invite";

export type InviteResult = "ok" | "invalid";

/**
 * Langkah pertama daftar: cek kode, lalu simpan di cookie httpOnly. Kode baru benar-benar
 * dipakai (atomik) saat user dibuat, di hook Better Auth, baik lewat email maupun Google.
 */
export async function acceptInvite(code: string): Promise<InviteResult> {
  const normalized = normalizeInvite(code);
  if (!/^[A-Z0-9-]{6,32}$/.test(normalized) || !(await isInviteUsable(normalized))) return "invalid";
  (await cookies()).set(INVITE_COOKIE, normalized, {
    httpOnly: true,
    sameSite: "lax", // tetap terkirim saat kembali dari Google (navigasi top-level)
    secure: process.env.NODE_ENV === "production",
    path: "/api/auth",
    maxAge: 30 * 60,
  });
  return "ok";
}
