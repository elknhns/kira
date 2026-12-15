import "server-only";
import { pool } from "./db";

/** Cookie berisi kode undangan, dipasang sebelum daftar (email maupun Google) dan dibaca hook Better Auth. */
export const INVITE_COOKIE = "kira_invite";

const PREFIX = "KIRA-";

/**
 * Kode dibandingkan dalam huruf besar tanpa spasi, jadi "kira-7q4m-x2pd " = "KIRA-7Q4M-X2PD".
 * Bagian acaknya Crockford base32 (cmd/invite): O dibaca 0, I/L dibaca 1. Awalan KIRA- tidak
 * ikut dipetakan karena mengandung huruf I.
 */
export function normalizeInvite(code: string): string {
  const upper = code.trim().toUpperCase();
  if (!upper.startsWith(PREFIX)) return upper;
  return PREFIX + upper.slice(PREFIX.length).replace(/O/g, "0").replace(/[IL]/g, "1");
}

/** Masih bisa dipakai? Dipanggil sebelum alur daftar dimulai, supaya user tahu lebih awal. */
export async function isInviteUsable(code: string): Promise<boolean> {
  const { rowCount } = await pool.query(
    `SELECT 1 FROM auth.invite WHERE code = $1 AND used_at IS NULL AND (expires_at IS NULL OR expires_at > now())`,
    [normalizeInvite(code)],
  );
  return rowCount === 1;
}

/**
 * Pakai kode dalam satu UPDATE atomik: dua pendaftaran serentak dengan kode yang sama,
 * hanya satu yang mendapat baris. false = kode tidak ada, sudah dipakai, atau kedaluwarsa.
 */
export async function consumeInvite(code: string, email: string): Promise<boolean> {
  const { rowCount } = await pool.query(
    `UPDATE auth.invite SET used_at = now(), used_email = $2
      WHERE code = $1 AND used_at IS NULL AND (expires_at IS NULL OR expires_at > now())`,
    [normalizeInvite(code), email],
  );
  return rowCount === 1;
}

/** Catat siapa pemakainya setelah user benar-benar dibuat. */
export async function attachInviteUser(email: string, userId: string): Promise<void> {
  await pool.query(`UPDATE auth.invite SET used_by = $2 WHERE used_email = $1 AND used_by IS NULL`, [email, userId]);
}
