"use client";

import { useEffect, useRef, useState } from "react";
import * as Comlink from "comlink";
import type { EngineApi } from "./engine.worker";
import type { ProjectionResult, ScenarioInput } from "./types";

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

export type ProjectionState =
  | { status: "loading"; results?: undefined; error?: undefined }
  | { status: "ready"; results: ProjectionResult[]; error?: undefined }
  | { status: "error"; results?: ProjectionResult[]; error: string };

/**
 * Jalankan skenario di Web Worker. Saat slider digeser cepat, hanya satu permintaan yang
 * berjalan; permintaan berikutnya menunggu dan yang sudah usang dibuang (latest wins),
 * jadi antrean tidak menumpuk dan grafik selalu menampilkan input terbaru.
 */
export function useProjection(inputs: ScenarioInput[]): ProjectionState {
  const [state, setState] = useState<ProjectionState>({ status: "loading" });
  const busy = useRef(false);
  const pending = useRef<ScenarioInput[] | null>(null);
  const latest = useRef(0);
  const key = JSON.stringify(inputs);

  useEffect(() => {
    const id = ++latest.current;
    const run = async (batch: ScenarioInput[], batchId: number) => {
      const remote = getEngine();
      busy.current = true;
      try {
        const results = await remote.project(batch);
        if (batchId === latest.current) setState({ status: "ready", results });
      } catch (err) {
        if (batchId === latest.current) {
          setState((prev) => ({ status: "error", results: prev.results, error: err instanceof Error ? err.message : String(err) }));
        }
      } finally {
        busy.current = false;
        const next = pending.current;
        pending.current = null;
        if (next) void run(next, latest.current);
      }
    };
    const batch = JSON.parse(key) as ScenarioInput[];
    if (busy.current) pending.current = batch;
    else void run(batch, id);
  }, [key]);

  return state;
}
