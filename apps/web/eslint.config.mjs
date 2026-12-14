import { defineConfig, globalIgnores } from "eslint/config";
import nextVitals from "eslint-config-next/core-web-vitals";
import nextTs from "eslint-config-next/typescript";

const eslintConfig = defineConfig([
  ...nextVitals,
  ...nextTs,
  // Override default ignores of eslint-config-next.
  globalIgnores([
    // Default ignores of eslint-config-next:
    ".next/**",
    "out/**",
    "build/**",
    "next-env.d.ts",
    // Disalin dari toolchain Go (task engine:build), bukan kode kita.
    "lib/engine/wasm_exec.js",
    // Output build Storybook, Lighthouse, dan Playwright.
    "storybook-static/**",
    "perf/lighthouse/**",
    "visual/results/**",
    "visual/report/**",
  ]),
]);

export default eslintConfig;
