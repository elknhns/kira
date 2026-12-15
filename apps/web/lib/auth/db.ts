import "server-only";
import { Pool } from "pg";

// Satu pool kecil per instance (Fluid Compute memakai ulang instance).
// Next.js hanya menyentuh schema `auth` (Better Auth + undangan); data uang tetap lewat Go API.
const globalForPool = globalThis as unknown as { authPool?: Pool };

export const pool =
  globalForPool.authPool ??
  new Pool({ connectionString: process.env.DATABASE_URL, max: 3, idleTimeoutMillis: 10_000 });

if (process.env.NODE_ENV !== "production") globalForPool.authPool = pool;
