"use client";

import { memo, useState } from "react";
import { ParentSize } from "@visx/responsive";
import { scaleLinear } from "@visx/scale";
import { Area, LinePath } from "@visx/shape";
import { curveMonotoneX } from "@visx/curve";
import { formatMoney, formatMoneyCompact, type AppLocale } from "@/lib/money";
import { formatMonthLong } from "@/lib/format/date";

export type FanBand = { p10: number; p50: number; p90: number };

const HEIGHT = 220;
const M = { top: 12, right: 14, bottom: 26, left: 60 };

/**
 * Fan chart Monte Carlo: pita 10–90 persen jalur, garis median, dan (opsional) garis putus-putus
 * proyeksi tanpa naik-turun pasar sebagai pembanding. Nilai float dari engine simulasi.
 */
export const FanChart = memo(function FanChart(props: {
  months: string[];
  bands: FanBand[];
  expected?: number[];
  labels: { p10: string; p50: string; p90: string; expected: string };
  locale: AppLocale;
  ariaLabel: string;
}) {
  return (
    <div role="img" aria-label={props.ariaLabel} className="relative w-full" style={{ height: HEIGHT }}>
      <ParentSize debounceTime={50}>{({ width }) => (width > 0 ? <Plot width={width} {...props} /> : null)}</ParentSize>
    </div>
  );
});

const money = (v: number, locale: AppLocale) => formatMoney(String(Math.round(v)), "IDR", locale);

function Plot({ width, months, bands, expected, labels, locale }: {
  width: number;
  months: string[];
  bands: FanBand[];
  expected?: number[];
  labels: { p10: string; p50: string; p90: string; expected: string };
  locale: AppLocale;
}) {
  const [active, setActive] = useState<number | null>(null);
  const last = months.length - 1;
  const lo = Math.min(0, ...bands.map((b) => b.p10), ...(expected ?? []));
  const hi = Math.max(1, ...bands.map((b) => b.p90), ...(expected ?? []));
  const y = scaleLinear<number>({ domain: [lo, hi * 1.05], range: [HEIGHT - M.bottom, M.top], nice: true });
  const x = scaleLinear<number>({ domain: [0, last], range: [M.left, width - M.right] });
  const yearStep = width < 420 ? 5 : 2;
  const startYear = Number(months[0]?.slice(0, 4));
  const yearTicks = months
    .map((m, i) => ({ m, i, year: Number(m.slice(0, 4)) }))
    .filter(({ m, i, year }) => (i === 0 || m.endsWith("-01")) && (year - startYear) % yearStep === 0 && x(last) - x(i) > 24);

  const onMove = (e: React.PointerEvent<SVGRectElement>) => {
    const box = e.currentTarget.getBoundingClientRect();
    setActive(Math.max(0, Math.min(last, Math.round(x.invert(e.clientX - box.left + M.left)))));
  };

  return (
    <>
      <svg width={width} height={HEIGHT} aria-hidden className="touch-pan-y select-none">
        {y.ticks(4).map((t) => (
          <g key={t}>
            <line x1={M.left} x2={width - M.right} y1={y(t)} y2={y(t)} stroke={t === 0 ? "var(--kira-chart-baseline)" : "var(--kira-border)"} />
            <text x={M.left - 8} y={y(t)} dy="0.32em" textAnchor="end" className="fill-muted text-[11px]">
              {formatMoneyCompact(t, locale)}
            </text>
          </g>
        ))}
        {yearTicks.map(({ i, year }) => (
          <text key={i} x={x(i)} y={HEIGHT - 6} textAnchor={i === 0 ? "start" : "middle"} className="fill-muted text-[11px]">
            {year}
          </text>
        ))}

        <Area data={bands} x={(_, i) => x(i)} y0={(b) => y(b.p10)} y1={(b) => y(b.p90)} curve={curveMonotoneX}
          fill="var(--kira-primary)" fillOpacity={0.16} />
        {expected && (
          <LinePath data={expected} x={(_, i) => x(i)} y={(v) => y(v)} curve={curveMonotoneX}
            stroke="var(--kira-chart-baseline)" strokeWidth={2} strokeDasharray="5 4" />
        )}
        <LinePath data={bands} x={(_, i) => x(i)} y={(b) => y(b.p50)} curve={curveMonotoneX} stroke="var(--kira-primary)" strokeWidth={2.5} />

        {active !== null && (
          <line x1={x(active)} x2={x(active)} y1={M.top} y2={HEIGHT - M.bottom} stroke="var(--kira-chart-baseline)" strokeDasharray="3 3" />
        )}
        <rect x={M.left} y={0} width={Math.max(0, width - M.left - M.right)} height={HEIGHT} fill="transparent"
          onPointerMove={onMove} onPointerDown={onMove} onPointerLeave={() => setActive(null)} />
      </svg>
      {active !== null && (
        <div className="pointer-events-none absolute top-0 rounded-input bg-inverse px-2.5 py-1.5 text-xs text-on-inverse shadow"
          style={{ left: Math.min(Math.max(x(active) - 95, 0), width - 190), width: 190 }}>
          <div className="text-on-inverse/70">{formatMonthLong(months[active], locale)}</div>
          {([["p90", bands[active].p90], ["p50", bands[active].p50], ["p10", bands[active].p10]] as const).map(([k, v]) => (
            <div key={k} className="flex justify-between gap-2">
              <span className="text-on-inverse/70">{labels[k]}</span>
              <span className="tabular font-bold">{money(v, locale)}</span>
            </div>
          ))}
          {expected && (
            <div className="flex justify-between gap-2">
              <span className="text-on-inverse/70">{labels.expected}</span>
              <span className="tabular font-bold">{money(expected[active], locale)}</span>
            </div>
          )}
        </div>
      )}
    </>
  );
}
