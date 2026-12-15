"use client";
import { passkeyClient } from "@better-auth/passkey/client";
import { createAuthClient } from "better-auth/react";

// Klien browser untuk /api/auth (origin sama, jadi baseURL tidak perlu).
export const authClient = createAuthClient({ plugins: [passkeyClient()] });
