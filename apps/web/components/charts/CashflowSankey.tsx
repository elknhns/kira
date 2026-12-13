"use client";

import { ParentSize } from "@visx/responsive";
import { Sankey, sankeyLinkHorizontal, type SankeyNode } from "@visx/sankey";
import { spreadLabels } from "@/lib/charts/labels";
import { formatMoneyCompact, toPlotValue, type AppLocale } from "@/lib/money";

export type FlowNode = { id: string; kind: "income" | "hub" | "expense" | "saved" | "deficit"; label?: string };
export type FlowLink = { source: string; target: string; value: string };

type N = { id: string; kind: FlowNode["kind"]; label: string; amount: string };
type L = { amount: string };

/**
 * Sankey pemasukan → pengeluaran. Lebar aliran memakai toPlotValue (geometri saja);
 * label nominal diformat dari string asli. Tabel alternatif dirender oleh induknya.
 */
export function CashflowSankey({ nodes, links, locale, ariaLabel }: {
  nodes: (FlowNode & { label: string; amount: string })[];
  links: FlowLink[];
  locale: AppLocale;
  ariaLabel: string;
}) {
  const height = Math.max(240, nodes.filter((n) => n.kind === "expense" || n.kind === "saved").length * LABEL_GAP + 16);
  return (
    <div role="img" aria-label={ariaLabel} className="w-full" style={{ height }}>
      <ParentSize debounceTime={50}>
        {({ width }) => (width > 0 ? <Plot width={width} height={height} nodes={nodes} links={links} locale={locale} /> : null)}
      </ParentSize>
    </div>
  );
}

const LABEL_GAP = 34;

const ORDER: Record<FlowNode["kind"], number> = { income: 0, deficit: 1, hub: 2, saved: 3, expense: 4 };

function Plot({ width, height, nodes, links, locale }: {
  width: number;
  height: number;
  nodes: N[];
  links: FlowLink[];
  locale: AppLocale;
}) {
  const labelSpace = Math.min(170, Math.round(width * 0.45));
  const index = new Map(nodes.map((n, i) => [n.id, i]));
  const root = {
    nodes: nodes.map((n) => ({ ...n })),
    links: links.map((l) => ({ source: index.get(l.source)!, target: index.get(l.target)!, value: toPlotValue(l.value), amount: l.value })),
  };
  const sortNodes = (a: SankeyNode<N, L>, b: SankeyNode<N, L>) =>
    ORDER[a.kind] - ORDER[b.kind] || (b.value ?? 0) - (a.value ?? 0);

  return (
    <svg width={width} height={height} aria-hidden>
      <Sankey<N, L> root={root} size={[width - labelSpace, height]} nodeWidth={10} nodePadding={12} nodeSort={sortNodes} iterations={0}>
        {({ graph }) => {
          const path = sankeyLinkHorizontal<N, L>();
          const rightNodes = graph.nodes
            .filter((n) => n.kind === "expense" || n.kind === "saved")
            .sort((a, b) => (a.y0 ?? 0) - (b.y0 ?? 0));
          const spread = spreadLabels(rightNodes.map((n) => ((n.y0 ?? 0) + (n.y1 ?? 0)) / 2), LABEL_GAP, LABEL_GAP / 2, height - LABEL_GAP / 2);
          const labelY = new Map(rightNodes.map((n, i) => [n.id, spread[i]]));
          return (
            <g>
              {graph.links.map((l, i) => {
                const target = l.target as SankeyNode<N, L>;
                const source = l.source as SankeyNode<N, L>;
                const color = target.kind === "saved" ? "var(--kira-primary)" : source.kind === "deficit" ? "var(--kira-danger)" : "var(--kira-chart-baseline)";
                return <path key={i} d={path(l) ?? undefined} fill="none" stroke={color} strokeOpacity={target.kind === "saved" ? 0.45 : 0.3} strokeWidth={Math.max(1, l.width ?? 1)} />;
              })}
              {graph.nodes.map((n) => {
                const x0 = n.x0 ?? 0, x1 = n.x1 ?? 0, y0 = n.y0 ?? 0, y1 = n.y1 ?? 0;
                const right = n.kind === "expense" || n.kind === "saved";
                const fill = n.kind === "saved" ? "var(--kira-primary)" : n.kind === "deficit" ? "var(--kira-danger)" : n.kind === "expense" ? "var(--kira-text-muted)" : "var(--kira-hero)";
                const mid = (y0 + y1) / 2;
                const cy = labelY.get(n.id) ?? mid;
                return (
                  <g key={n.id}>
                    <rect x={x0} y={y0} width={x1 - x0} height={Math.max(2, y1 - y0)} rx={2} fill={fill} />
                    {right && Math.abs(cy - mid) > 4 && (
                      <path d={`M${x1 + 1},${mid} L${x1 + 5},${cy}`} stroke="var(--kira-border)" fill="none" />
                    )}
                    <text x={right ? x1 + 8 : x1 + 6} y={cy} textAnchor="start" className="text-[12px]"
                      style={right ? undefined : { paintOrder: "stroke", stroke: "var(--kira-surface)", strokeWidth: 4, strokeLinejoin: "round" }}>
                      <tspan x={right ? x1 + 8 : x1 + 6} dy={right ? "-0.2em" : "-0.3em"} className="fill-text font-semibold">{n.label}</tspan>
                      <tspan x={right ? x1 + 8 : x1 + 6} dy="1.25em" className="fill-muted tabular">{formatMoneyCompact(n.amount, locale)}</tspan>
                    </text>
                  </g>
                );
              })}
            </g>
          );
        }}
      </Sankey>
    </svg>
  );
}
