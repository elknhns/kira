"use client";

import { memo, useState } from "react";
import { ParentSize } from "@visx/responsive";
import { scaleLinear } from "@visx/scale";
import { AreaClosed, LinePath } from "@visx/shape";
import { curveMonotoneX } from "@visx/curve";
import { formatMoney, formatMoneyCompact, type AppLocale } from "@/lib/money";
import { formatMonthLong } from "@/lib/format/date";

export type ProjectionSeries = { id: "baseline" | "scenario"; label: string; values: number[] };
export type ProjectionMarker = { index: number; label: string };

const HEIGHT = 240;
const M = { top: 18, right: 14, bottom: 26, left: 60 };

/**
 * Grafik proyeksi dana likuid: baseline (garis putus-putus) vs skenario (garis utama).
 * Nilai berupa float dari engine simulasi (pengecualian aturan uang); teks dibulatkan ke rupiah.
 * Di-memo: saat slider digeser hanya dirender ulang kalau datanya berubah.
 */
export const ProjectionChart = memo(function ProjectionChart(props: {
  months: string[];
  series: ProjectionSeries[];
  markers: ProjectionMarker[];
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

function Plot({ width, months, series, markers, locale }: {
  width: number;
  months: string[];
  series: ProjectionSeries[];
  markers: ProjectionMarker[];
  locale: AppLocale;
}) {
  const [active, setActive] = useState<number | null>(null);
  const last = months.length - 1;
  const all = series.flatMap((s) => s.values);
  const lo = Math.min(0, ...all);
  const hi = Math.max(...all, 1);
  const y = scaleLinear<number>({ domain: [lo, hi * 1.05], range: [HEIGHT - M.bottom, M.top], nice: true });
  const x = scaleLinear<number>({ domain: [0, last], range: [M.left, width - M.right] });
  const yearStep = width < 420 ? 5 : 2;
  const startYear = Number(months[0]?.slice(0, 4));
  const yearTicks = months
    .map((m, i) => ({ m, i, year: Number(m.slice(0, 4)) }))
    .filter(({ m, i, year }) => (i === 0 || m.endsWith("-01")) && (year - startYear) % yearStep === 0 && x(last) - x(i) > 24);

  const main = series.find((s) => s.id === "scenario") ?? series[0];
  const onMove = (e: React.PointerEvent<SVGRectElement>) => {
    const box = e.currentTarget.getBoundingClientRect();
    setActive(Math.max(0, Math.min(last, Math.round(x.invert(e.clientX - box.left + M.left)))));
  };

  return (
    <>
      <svg width={width} height={HEIGHT} aria-hidden className="touch-pan-y select-none">
        <defs>
          <linearGradient id="proj-fill" x1="0" x2="0" y1="0" y2="1">
            <stop offset="0%" stopColor="var(--kira-primary)" stopOpacity={0.2} />
            <stop offset="100%" stopColor="var(--kira-primary)" stopOpacity={0} />
          </linearGradient>
        </defs>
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
        {!yearTicks.some((tk) => tk.year === Number(months[last]?.slice(0, 4))) && (
          <text x={x(last)} y={HEIGHT - 6} textAnchor="end" className="fill-muted text-[11px]">{months[last]?.slice(0, 4)}</text>
        )}

        <AreaClosed data={main.values} x={(_, i) => x(i)} y={(v) => y(v)} yScale={y} curve={curveMonotoneX} fill="url(#proj-fill)" />
        {series.map((s) =>
          s.id === main.id ? null : (
            <LinePath key={s.id} data={s.values} x={(_, i) => x(i)} y={(v) => y(v)} curve={curveMonotoneX}
              stroke="var(--kira-chart-baseline)" strokeWidth={2} strokeDasharray="5 4" />
          ),
        )}
        <LinePath data={main.values} x={(_, i) => x(i)} y={(v) => y(v)} curve={curveMonotoneX} stroke="var(--kira-primary)" strokeWidth={2.5} />

        {markers.map((mk) => (
          <g key={mk.label}>
            <line x1={x(mk.index)} x2={x(mk.index)} y1={M.top} y2={HEIGHT - M.bottom} stroke="var(--kira-primary)" strokeDasharray="2 3" />
            <circle cx={x(mk.index)} cy={y(main.values[mk.index])} r={5} fill="var(--kira-surface)" stroke="var(--kira-primary)" strokeWidth={2.5} />
            <text x={x(mk.index)} y={M.top - 4} textAnchor={x(mk.index) > width - 60 ? "end" : x(mk.index) < M.left + 40 ? "start" : "middle"}
              className="fill-primary text-[11px] font-bold">{mk.label}</text>
          </g>
        ))}

        {active !== null && (
          <line x1={x(active)} x2={x(active)} y1={M.top} y2={HEIGHT - M.bottom} stroke="var(--kira-chart-baseline)" strokeDasharray="3 3" />
        )}
        <rect x={M.left} y={0} width={Math.max(0, width - M.left - M.right)} height={HEIGHT} fill="transparent"
          onPointerMove={onMove} onPointerDown={onMove} onPointerLeave={() => setActive(null)} />
      </svg>
      {active !== null && (
        <div className="pointer-events-none absolute top-0 rounded-input bg-inverse px-2.5 py-1.5 text-xs text-on-inverse shadow"
          style={{ left: Math.min(Math.max(x(active) - 85, 0), width - 170), width: 170 }}>
          <div className="text-on-inverse/70">{formatMonthLong(months[active], locale)}</div>
          {series.map((s) => (
            <div key={s.id} className="flex justify-between gap-2">
              <span className="text-on-inverse/70">{s.label}</span>
              <span className="tabular font-bold">{money(s.values[active], locale)}</span>
            </div>
          ))}
        </div>
      )}
    </>
  );
}
