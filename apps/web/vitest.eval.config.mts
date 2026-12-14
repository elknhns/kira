import { existsSync } from "node:fs";
import { fileURLToPath } from "node:url";
import { defineConfig } from "vitest/config";

// Eval asisten Kira (task eval): memanggil model sungguhan, jadi terpisah dari test biasa.
// Lokal: AI_GATEWAY_API_KEY dari apps/web/.env.local, API_BASE_URL dari .env di root.
// Di CI keduanya datang dari environment (variabel yang sudah ada tidak ditimpa).
for (const file of [".env.local", "../../.env"]) {
  if (existsSync(file)) process.loadEnvFile(file);
}

export default defineConfig({
  resolve: {
    alias: {
      "@": fileURLToPath(new URL(".", import.meta.url)),
      // Paket server-only hanya bisa di-import di server Next.js (kondisi react-server).
      "server-only": fileURLToPath(new URL("./features/kira/evals/server-only.ts", import.meta.url)),
    },
  },
  test: {
    include: ["features/kira/evals/**/*.eval.ts"],
    environment: "node",
    testTimeout: 120_000,
    hookTimeout: 60_000,
  },
});
