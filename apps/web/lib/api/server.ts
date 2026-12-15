import "server-only";
import { createKiraClient } from "@kira/api-client";
import { getApiToken } from "@/lib/auth/session";

// Satu-satunya jalan ke Go API dari server Next.js. Setiap request membawa JWT
// (user yang masuk, atau user demo) yang diverifikasi Go dengan kunci publik dari auth.v_jwks.
// URL dibaca saat request: di Vercel, API_BASE_URL berasal dari service binding
// yang hanya ada saat runtime, bukan saat build.
// Token disisipkan lewat fetch, bukan client.use(): middleware openapi-fetch membuat id request
// dengan Math.random() sebelum akses dinamis apa pun, dan cacheComponents menolaknya saat prerender.
export function api() {
  return createKiraClient(process.env.API_BASE_URL ?? "http://localhost:8080", {
    fetch: async (input: RequestInfo | URL, init?: RequestInit) => {
      const req = new Request(input, init);
      req.headers.set("Authorization", `Bearer ${await getApiToken()}`);
      return fetch(req);
    },
  });
}

export class ApiError extends Error {
  constructor(public code: string, public status: number) {
    super(`Kira API ${status}: ${code}`);
  }
}

/** Ambil data atau lempar ApiError dengan code yang stabil (RFC 9457). */
export async function unwrap<T>(p: Promise<{ data?: T; error?: unknown; response: Response }>): Promise<T> {
  const { data, error, response } = await p;
  if (data === undefined) {
    const code = (error as { code?: string } | undefined)?.code ?? "UNKNOWN";
    throw new ApiError(code, response.status);
  }
  return data;
}
