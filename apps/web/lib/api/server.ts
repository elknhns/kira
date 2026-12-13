import "server-only";
import { createKiraClient } from "@kira/api-client";

// Satu-satunya jalan ke Go API dari server Next.js.
// Nanti: menyisipkan JWT user dari Better Auth.
// URL dibaca saat request: di Vercel, API_BASE_URL berasal dari service binding
// yang hanya ada saat runtime, bukan saat build.
export function api() {
  return createKiraClient(process.env.API_BASE_URL ?? "http://localhost:8080");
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
