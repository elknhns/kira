// Test paritas: jalankan fixture engine di WASM (Node) dan bandingkan byte-per-byte dengan
// golden yang dihasilkan Go native (go test ./... di packages/engine).
// Pemakaian: node packages/engine/scripts/parity.mjs
// (memakai apps/web/public/engine/engine.wasm dan apps/web/lib/engine/wasm_exec.js, file yang sama dengan produksi)
import { readFile, readdir } from "node:fs/promises";
import path from "node:path";
import { fileURLToPath } from "node:url";

const here = path.dirname(fileURLToPath(import.meta.url));
const fixtures = path.join(here, "..", "testdata", "fixtures");
const web = path.join(here, "..", "..", "..", "apps", "web");

await import(path.join(web, "lib", "engine", "wasm_exec.js")); // mendefinisikan globalThis.Go
const ready = new Promise((resolve) => (globalThis.onKiraEngineReady = resolve));
const go = new globalThis.Go();
const { instance } = await WebAssembly.instantiate(await readFile(path.join(web, "public", "engine", "engine.wasm")), go.importObject);
go.run(instance);
await ready;

let failed = 0;
const inputs = (await readdir(fixtures)).filter((f) => f.endsWith(".input.json")).sort();
for (const file of inputs) {
  const input = JSON.parse(await readFile(path.join(fixtures, file), "utf8"));
  const golden = (await readFile(path.join(fixtures, file.replace(".input.json", ".golden.json")), "utf8"));
  const out = globalThis.kiraEngine.project(input);
  if (!out.ok) {
    console.error(`✗ ${file}: ${out.error}`);
    failed++;
  } else if (out.result !== golden) {
    const at = [...out.result].findIndex((c, i) => c !== golden[i]);
    console.error(`✗ ${file}: berbeda mulai karakter ${at}\n  wasm:   ${out.result.slice(at - 40, at + 40)}\n  native: ${golden.slice(at - 40, at + 40)}`);
    failed++;
  } else {
    console.log(`✓ ${file}`);
  }
}

const mcDir = path.join(here, "..", "testdata", "montecarlo");
const mcInputs = (await readdir(mcDir)).filter((f) => f.endsWith(".input.json")).sort();
for (const file of mcInputs) {
  const input = JSON.parse(await readFile(path.join(mcDir, file), "utf8"));
  const golden = await readFile(path.join(mcDir, file.replace(".input.json", ".golden.json")), "utf8");
  const t0 = performance.now();
  const out = globalThis.kiraEngine.monteCarlo(input);
  const ms = (performance.now() - t0).toFixed(0);
  if (!out.ok) {
    console.error(`✗ montecarlo/${file}: ${out.error}`);
    failed++;
  } else if (out.result !== golden) {
    const at = [...out.result].findIndex((c, i) => c !== golden[i]);
    console.error(`✗ montecarlo/${file}: berbeda mulai karakter ${at}\n  wasm:   ${out.result.slice(at - 40, at + 40)}\n  native: ${golden.slice(at - 40, at + 40)}`);
    failed++;
  } else {
    console.log(`✓ montecarlo/${file} (${input.paths} jalur, ${ms} ms)`);
  }
}

const bad = globalThis.kiraEngine.project({ start_month: "2026-13", horizon_months: 12 });
if (bad.ok || !bad.error.includes("tidak valid")) {
  console.error("✗ input tidak valid harus ditolak", bad);
  failed++;
} else {
  console.log("✓ input tidak valid ditolak");
}

if (failed > 0) process.exit(1);
console.log(`Paritas WASM = Go native untuk ${inputs.length} fixture proyeksi + ${mcInputs.length} fixture Monte Carlo.`);
process.exit(0);
