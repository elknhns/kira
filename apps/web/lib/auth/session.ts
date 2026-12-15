import "server-only";
import { cache } from "react";
import { headers } from "next/headers";
import { connection } from "next/server";
import { auth } from "./auth";

/** Sesi user saat ini (null = pengunjung demo). Di-cache per request. */
export const getSession = cache(async () => auth.api.getSession({ headers: await headers() }));

/**
 * JWT berumur pendek untuk Go API. Tanpa sesi, sub = user demo (Raka): pengunjung tetap
 * melihat data contoh tanpa daftar, dan Go menjaga user demo hanya-baca.
 * Satu token per request (React cache), ditandatangani kunci di auth.jwks.
 */
export const getApiToken = cache(async (): Promise<string> => {
  // Token memuat iat/exp (Date.now) dan tanda tangan baru: hanya saat request, tidak saat prerender.
  await connection();
  const session = await getSession();
  const sub = session?.user.id ?? process.env.DEMO_USER_ID;
  if (!sub) throw new Error("DEMO_USER_ID belum diisi");
  const { token } = await auth.api.signJWT({ body: { payload: { sub } } });
  return token;
});
