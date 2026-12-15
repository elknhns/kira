import "server-only";
import { passkey } from "@better-auth/passkey";
import { betterAuth } from "better-auth";
import { APIError } from "better-auth/api";
import { nextCookies } from "better-auth/next-js";
import { jwt } from "better-auth/plugins";
import { PostgresDialect } from "kysely";
import { pool } from "./db";
import { attachInviteUser, consumeInvite, INVITE_COOKIE } from "./invite";

/** Klaim yang juga dipatok di Go (`internal/auth`): token dari penerbit lain ditolak. */
export const JWT_ISSUER = "kira-web";
export const JWT_AUDIENCE = "kira-api";

// Production: BETTER_AUTH_URL (domain tetap, passkey terikat ke situ). Preview: URL deploy itu sendiri.
const baseURL =
  process.env.BETTER_AUTH_URL ??
  (process.env.VERCEL_URL ? `https://${process.env.VERCEL_URL}` : "http://localhost:3000");
const google =
  process.env.GOOGLE_CLIENT_ID && process.env.GOOGLE_CLIENT_SECRET
    ? { clientId: process.env.GOOGLE_CLIENT_ID, clientSecret: process.env.GOOGLE_CLIENT_SECRET }
    : undefined;

export const auth = betterAuth({
  appName: "Kira",
  baseURL,
  database: { dialect: new PostgresDialect({ pool }), type: "postgres", schemaName: "auth" },
  // id = uuid, sama dengan kolom user_id di schema lain (ledger, budget, …).
  advanced: { database: { generateId: "uuid" } },
  // Tanpa verifikasi & reset sampai ada penyedia email (PLAN §11).
  emailAndPassword: { enabled: true, minPasswordLength: 10 },
  socialProviders: google ? { google } : {},
  databaseHooks: {
    user: {
      create: {
        // Beta tertutup: setiap user baru (email atau Google) harus membawa kode undangan.
        // ctx tersedia juga di callback OAuth, jadi satu tempat menjaga kedua jalur.
        before: async (user, ctx) => {
          const code = ctx?.getCookie(INVITE_COOKIE);
          if (!code || !(await consumeInvite(code, user.email))) {
            throw new APIError("FORBIDDEN", { message: "invite_required", code: "INVITE_REQUIRED" });
          }
          return { data: user };
        },
        after: async (user) => attachInviteUser(user.email, user.id),
      },
    },
  },
  plugins: [
    jwt({
      jwt: { issuer: JWT_ISSUER, audience: JWT_AUDIENCE, expirationTime: "5m" },
      // Token hanya dipakai server→Go; jangan bocorkan ke header respons browser.
      disableSettingJwtHeader: true,
    }),
    passkey({ rpID: new URL(baseURL).hostname, rpName: "Kira", origin: baseURL }),
    nextCookies(), // harus terakhir: meneruskan Set-Cookie dari server action
  ],
});

export type Session = typeof auth.$Infer.Session;
