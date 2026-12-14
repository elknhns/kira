/// <reference lib="webworker" />
// Web Worker yang menjalankan engine Go (WASM). Dipanggil lewat Comlink dari useProjection.
// wasm_exec.js (dari toolchain Go yang sama dengan engine.wasm) dibundel sebagai side effect
// dan mendefinisikan globalThis.Go.
import * as Comlink from "comlink";
import "./wasm_exec.js";
import type { MonteCarloOptions, MonteCarloResult, ProjectionResult, ScenarioInput } from "./types";

type GoRuntime = { importObject: WebAssembly.Imports; run(instance: WebAssembly.Instance): Promise<void> };
type EngineOut = { ok: true; result: string } | { ok: false; error: string };
type EngineGlobal = typeof globalThis & {
  Go: new () => GoRuntime;
  onKiraEngineReady?: () => void;
  kiraEngine: {
    project(input: ScenarioInput): EngineOut;
    monteCarlo(options: MonteCarloOptions): EngineOut;
  };
};
const g = globalThis as EngineGlobal;

let loading: Promise<void> | undefined;

function load(): Promise<void> {
  loading ??= (async () => {
    const ready = new Promise<void>((resolve) => (g.onKiraEngineReady = resolve));
    const go = new g.Go();
    const source = fetch("/engine/engine.wasm");
    const { instance } = await WebAssembly.instantiateStreaming(source, go.importObject).catch(async () =>
      // Fallback bila server tidak mengirim Content-Type application/wasm.
      WebAssembly.instantiate(await (await fetch("/engine/engine.wasm")).arrayBuffer(), go.importObject),
    );
    void go.run(instance);
    await ready;
  })();
  return loading;
}

const api = {
  /** Muat engine lebih awal (mis. saat halaman dibuka), sebelum slider pertama digeser. */
  warmup: () => load(),
  /** Jalankan beberapa skenario sekaligus (mis. baseline + skenario) dalam satu pesan. */
  async project(inputs: ScenarioInput[]): Promise<ProjectionResult[]> {
    await load();
    return inputs.map((input) => {
      const out = g.kiraEngine.project(input);
      if (!out.ok) throw new Error(out.error);
      return JSON.parse(out.result) as ProjectionResult;
    });
  },
  /** Monte Carlo satu skenario (hasil sama untuk seed yang sama, juga di Go native). */
  async monteCarlo(options: MonteCarloOptions): Promise<MonteCarloResult> {
    await load();
    const out = g.kiraEngine.monteCarlo(options);
    if (!out.ok) throw new Error(out.error);
    return JSON.parse(out.result) as MonteCarloResult;
  },
};

export type EngineApi = typeof api;

Comlink.expose(api);
