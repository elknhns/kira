import { timingSafeEqual } from "node:crypto";

// Pintu penjadwal: Vercel Schedules hanya bisa memanggil path publik, sedangkan Go API
// privat (tanpa rewrite publik). Route ini memeriksa CRON_SECRET yang dikirim Vercel,
// lalu meneruskan ke /internal/jobs/{job} lewat service binding dengan JOBS_SECRET.
const JOBS = new Set(["fx", "news"]);

function authorized(header: string | null): boolean {
  const secret = process.env.CRON_SECRET;
  if (!secret || !header) return false;
  const a = Buffer.from(header);
  const b = Buffer.from(`Bearer ${secret}`);
  return a.length === b.length && timingSafeEqual(a, b);
}

async function handle(request: Request, ctx: RouteContext<"/api/jobs/[job]">) {
  const { job } = await ctx.params;
  if (!authorized(request.headers.get("authorization")) || !JOBS.has(job)) {
    return new Response(null, { status: 404 });
  }
  const res = await fetch(new URL(`/internal/jobs/${job}`, process.env.API_BASE_URL ?? "http://localhost:8080"), {
    method: "POST",
    headers: { authorization: `Bearer ${process.env.JOBS_SECRET ?? ""}` },
    cache: "no-store",
  });
  return new Response(await res.text(), { status: res.status, headers: { "content-type": "application/json" } });
}

export const GET = handle;
export const POST = handle;
