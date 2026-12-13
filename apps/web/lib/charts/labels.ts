/** Geser titik tengah label (urut naik) agar berjarak minimal `gap`, tetap di dalam [min, max]. */
export function spreadLabels(centers: number[], gap: number, min: number, max: number): number[] {
  const out = centers.map((c) => Math.max(min, c));
  for (let i = 1; i < out.length; i++) out[i] = Math.max(out[i], out[i - 1] + gap);
  const overflow = out.length ? out[out.length - 1] - max : 0;
  if (overflow > 0) {
    out[out.length - 1] = max;
    for (let i = out.length - 2; i >= 0; i--) out[i] = Math.min(out[i], out[i + 1] - gap);
  }
  return out;
}
