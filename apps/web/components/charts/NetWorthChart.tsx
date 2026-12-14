"use client";

import { useState } from "react";
import { ParentSize } from "@visx/responsive";
import { scaleLinear, scalePoint } from "@visx/scale";
import { AreaClosed, LinePath } from "@visx/shape";
import { curveMonotoneX } from "@visx/curve";
import { formatMoney, formatMoneyCompact, toPlotValue, type AppLocale } from "@/lib/money";
import { formatDate, formatMonthShort } from "@/lib/format/date";

export type NetWorthPoint = { date: string; net_worth: string; assets: string; liabilities: string };

const HEIGHT = 200;
const M = { top: 16, right: 12, bottom: 26, left: 60 };

/**
 * Grafik garis kekayaan bersih bulanan. Teks (sumbu, tooltip) diformat dari string asli;
 * angka hanya dipakai untuk posisi piksel (toPlotValue). Tabel alternatif dirender oleh induknya.
 */
export function NetWorthChart({ points, locale, ariaLabel, todayLabel }: {
  points: NetWorthPoint[];
  locale: AppLocale;
  ariaLabel: string;
  todayLabel: string;
}) {
  return (
    <div role="img" aria-label={ariaLabel} className="relative w-full" style={{ height: HEIGHT }}>
      <ParentSize debounceTime={50}>
        {({ width }) => (width > 0 ? <Plot width={width} points={points} locale={locale} todayLabel={todayLabel} /> : null)}
      </ParentSize>
    </div>
  );
}

function Plot({ width, points, locale, todayLabel }: { width: number; points: NetWorthPoint[]; locale: AppLocale; todayLabel: string }) {
  const [active, setActive] = useState<number | null>(null);
  const values = points.map((p) => toPlotValue(p.net_worth));
  const lo = Math.min(...values);
  const hi = Math.max(...values);
  const pad = (hi - lo) * 0.12 || hi * 0.1;
  const y = scaleLinear<number>({ domain: [Math.max(0, lo - pad), hi + pad], range: [HEIGHT - M.bottom, M.top], nice: true });
  const x = scalePoint<number>({ domain: points.map((_, i) => i), range: [M.left, width - M.right] });
  const xAt = (i: number) => x(i) ?? 0;
  const last = points.length - 1;
  const every = width < 420 ? 3 : width < 640 ? 2 : 1;

  const onMove = (e: React.PointerEvent<SVGRectElement>) => {
    const box = e.currentTarget.getBoundingClientRect();
    const px = e.clientX - box.left + M.left;
    const step = (width - M.left - M.right) / Math.max(1, last);
    setActive(Math.max(0, Math.min(last, Math.round((px - M.left) / step))));
  };

  const a = active !== null ? points[active] : null;
  return (
    <>
      <svg width={width} height={HEIGHT} aria-hidden className="touch-pan-y select-none">
        <defs>
          <linearGradient id="nw-fill" x1="0" x2="0" y1="0" y2="1">
            <stop offset="0%" stopColor="var(--kira-primary)" stopOpacity={0.22} />
            <stop offset="100%" stopColor="var(--kira-primary)" stopOpacity={0} />
          </linearGradient>
        </defs>
        {y.ticks(3).map((t) => (
          <g key={t}>
            <line x1={M.left} x2={width - M.right} y1={y(t)} y2={y(t)} stroke="var(--kira-border)" />
            <text x={M.left - 8} y={y(t)} dy="0.32em" textAnchor="end" className="fill-muted text-[11px]">
              {formatMoneyCompact(t, locale)}
            </text>
          </g>
        ))}
        <AreaClosed data={values} x={(_, i) => xAt(i)} y={(v) => y(v)} yScale={y} curve={curveMonotoneX} fill="url(#nw-fill)" />
        <LinePath data={values} x={(_, i) => xAt(i)} y={(v) => y(v)} curve={curveMonotoneX} stroke="var(--kira-primary)" strokeWidth={2.5} />
        {points.map((p, i) =>
          i % every === last % every ? (
            <text key={p.date} x={xAt(i)} y={HEIGHT - 6} textAnchor={i === last ? "end" : "middle"}
              className={`text-[11px] ${i === last ? "fill-text font-semibold" : "fill-muted"}`}>
              {i === last ? todayLabel : formatMonthShort(p.date, locale)}
            </text>
          ) : null,
        )}
        <circle cx={xAt(last)} cy={y(values[last])} r={4} fill="var(--kira-primary)" />
        {active !== null && (
          <g>
            <line x1={xAt(active)} x2={xAt(active)} y1={M.top} y2={HEIGHT - M.bottom} stroke="var(--kira-chart-baseline)" strokeDasharray="3 3" />
            <circle cx={xAt(active)} cy={y(values[active])} r={5} fill="var(--kira-surface)" stroke="var(--kira-primary)" strokeWidth={2.5} />
          </g>
        )}
        <rect x={M.left} y={0} width={Math.max(0, width - M.left - M.right)} height={HEIGHT} fill="transparent"
          onPointerMove={onMove} onPointerDown={onMove} onPointerLeave={() => setActive(null)} />
      </svg>
      {a && active !== null && (
        <div className="pointer-events-none absolute top-0 rounded-input bg-inverse px-2.5 py-1.5 text-xs text-on-inverse shadow"
          style={{ left: Math.min(Math.max(xAt(active) - 70, 0), width - 140), width: 140 }}>
          <div className="text-on-inverse/70">{formatDate(a.date, locale)}</div>
          <div className="tabular font-bold">{formatMoney(a.net_worth, "IDR", locale)}</div>
        </div>
      )}
    </>
  );
}
