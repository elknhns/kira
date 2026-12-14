"use client";

import { useEffect, useRef, useState } from "react";
import * as Comlink from "comlink";
import type { EngineApi } from "./engine.worker";
import type { MonteCarloOptions, MonteCarloResult, ProjectionResult, ScenarioInput } from "./types";

let shared: Comlink.Remote<EngineApi> | undefined;

/** Satu worker per tab, dibuat saat pertama dibutuhkan dan dipakai ulang antarhalaman. */
function getEngine(): Comlink.Remote<EngineApi> {
  if (!shared) {
    const worker = new Worker(new URL("./engine.worker.ts", import.meta.url), { type: "module" });
    shared = Comlink.wrap<EngineApi>(worker);
    void shared.warmup().catch(() => {});
  }
  return shared;
}

export type EngineState<T> =
  | { status: "loading"; results?: undefined; error?: undefined }
  | { status: "ready"; results: T; error?: undefined }
  | { status: "error"; results?: T; error: string };

/**
 * Jalankan pekerjaan engine di Web Worker. Saat input berubah cepat (slider), hanya satu
 * permintaan yang berjalan; permintaan berikutnya menunggu dan yang sudah usang dibuang
 * (latest wins), jadi antrean tidak menumpuk dan hasil selalu untuk input terbaru.
 * `args` null = jangan jalankan apa-apa.
 */
function useEngineTask<A, T>(args: A | null, run: (engine: Comlink.Remote<EngineApi>, args: A) => Promise<T>): EngineState<T> {
  const [state, setState] = useState<EngineState<T>>({ status: "loading" });
  const busy = useRef(false);
  const pending = useRef<A | null>(null);
  const latest = useRef(0);
  const runRef = useRef(run);
  useEffect(() => {
    runRef.current = run;
  });
  const key = args === null ? null : JSON.stringify(args);

  useEffect(() => {
    if (key === null) return;
    const id = ++latest.current;
    const exec = async (batch: A, batchId: number) => {
      busy.current = true;
      try {
        const results = await runRef.current(getEngine(), batch);
        if (batchId === latest.current) setState({ status: "ready", results });
      } catch (err) {
        if (batchId === latest.current) {
          setState((prev) => ({ status: "error", results: prev.results, error: err instanceof Error ? err.message : String(err) }));
        }
      } finally {
        busy.current = false;
        const next = pending.current;
        pending.current = null;
        if (next) void exec(next, latest.current);
      }
    };
    const batch = JSON.parse(key) as A;
    if (busy.current) pending.current = batch;
    else void exec(batch, id);
  }, [key]);

  return state;
}

export type ProjectionState = EngineState<ProjectionResult[]>;

/** Proyeksi beberapa skenario sekaligus (mis. baseline + skenario). */
export function useProjection(inputs: ScenarioInput[]): ProjectionState {
  return useEngineTask(inputs, (engine, batch) => engine.project(batch));
}

/** Monte Carlo satu skenario; null = tidak dijalankan. */
export function useMonteCarlo(options: MonteCarloOptions | null): EngineState<MonteCarloResult> {
  return useEngineTask(options, (engine, opts) => engine.monteCarlo(opts));
}
