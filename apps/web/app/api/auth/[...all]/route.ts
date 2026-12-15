import { toNextJsHandler } from "better-auth/next-js";
import { auth } from "@/lib/auth/auth";

// Semua endpoint Better Auth: /api/auth/sign-in/email, /api/auth/callback/google, /api/auth/passkey/…
export const { GET, POST } = toNextJsHandler(auth);
