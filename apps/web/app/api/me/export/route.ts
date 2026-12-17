import { getApiToken, getSession } from "@/lib/auth/session";

// Unduh semua data user (UU PDP). Go API privat, jadi browser lewat sini: Next.js memeriksa
// sesi, lalu meneruskan file dari /v1/me/export apa adanya (nama file & Content-Disposition dari Go).
// Pengunjung demo tidak punya data sendiri: 401 (Go juga menolak user demo).
export async function GET() {
  if (!(await getSession())) return new Response(null, { status: 401 });
  const res = await fetch(new URL("/v1/me/export", process.env.API_BASE_URL ?? "http://localhost:8080"), {
    headers: { authorization: `Bearer ${await getApiToken()}` },
    cache: "no-store",
  });
  const headers = new Headers({ "cache-control": "no-store" });
  for (const h of ["content-type", "content-disposition"]) {
    const v = res.headers.get(h);
    if (v) headers.set(h, v);
  }
  return new Response(res.body, { status: res.status, headers });
}
