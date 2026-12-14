// Data contoh deterministik untuk Storybook & visual regression (bentuknya mirip data Raka,
// tapi tidak bergantung pada API atau engine, jadi gambar grafik stabil).
import type { FanBand } from "./FanChart";
import type { FlowLink, FlowNode } from "./CashflowSankey";
import type { NetWorthPoint } from "./NetWorthChart";
import type { ProjectionSeries } from "./ProjectionChart";

export function monthsFrom(start: string, count: number): string[] {
  const [y, m] = start.split("-").map(Number);
  return Array.from({ length: count }, (_, i) => {
    const t = y * 12 + (m - 1) + i;
    return `${Math.floor(t / 12)}-${String((t % 12) + 1).padStart(2, "0")}`;
  });
}

/** Saldo yang ditabung tiap bulan dengan return tahunan tetap. */
function grow(start: number, monthly: number, annual: number, n: number): number[] {
  const r = Math.pow(1 + annual, 1 / 12) - 1;
  const out: number[] = [];
  let b = start;
  for (let i = 0; i < n; i++) {
    out.push(Math.round(b));
    b = b * (1 + r) + monthly;
  }
  return out;
}

const NW_MONTHS = monthsFrom("2025-12", 13);
const NW = [148, 151.5, 149.2, 156.8, 160.1, 163.4, 161.9, 168.2, 172.5, 176.1, 181.4, 186.2, 191.06];
export const NET_WORTH_POINTS: NetWorthPoint[] = NW_MONTHS.map((m, i) => {
  const net = Math.round(NW[i] * 1_000_000);
  const liabilities = 32_000_000 - i * 300_000;
  return { date: `${m}-28`, net_worth: String(net), assets: String(net + liabilities), liabilities: String(liabilities) };
});

export const PROJECTION_MONTHS = monthsFrom("2026-12", 121);
const baseline = grow(146_956_449, 6_400_000, 0.06, 121);
// Skenario KPR: DP + biaya keluar di bulan ke-20, tabungan berkurang karena cicilan.
const kpr = baseline.map((v, i) => (i < 20 ? v : Math.round(grow(baseline[20] - 287_500_000, 1_150_000, 0.06, 101)[i - 20])));
export const PROJECTION_SERIES: ProjectionSeries[] = [
  { id: "baseline", label: "Tanpa skenario", values: baseline },
  { id: "scenario", label: "Dengan KPR", values: kpr },
];

export const FAN_MONTHS = PROJECTION_MONTHS;
export const FAN_EXPECTED = baseline;
/** Pita melebar seiring waktu (σ ∝ √t), seperti hasil Monte Carlo. */
export const FAN_BANDS: FanBand[] = baseline.map((v, i) => {
  const spread = 0.1 * Math.sqrt(i / 12) * v * 0.9;
  return { p10: Math.round(v - spread * 1.1), p50: Math.round(v - spread * 0.08), p90: Math.round(v + spread) };
});
export const FAN_LABELS = { p10: "Pesimis (p10)", p50: "Median", p90: "Optimis (p90)", expected: "Tanpa naik-turun" };

type SankeyNode = FlowNode & { label: string; amount: string };
export const CASHFLOW_NODES: SankeyNode[] = [
  { id: "salary", kind: "income", label: "Gaji", amount: "18500000" },
  { id: "side", kind: "income", label: "Freelance", amount: "2000000" },
  { id: "hub", kind: "hub", label: "Pemasukan", amount: "20500000" },
  { id: "housing", kind: "expense", label: "Kos & tagihan", amount: "4200000" },
  { id: "food", kind: "expense", label: "Makan", amount: "3100000" },
  { id: "transport", kind: "expense", label: "Transportasi", amount: "1250000" },
  { id: "debt", kind: "expense", label: "Cicilan", amount: "3640000" },
  { id: "fun", kind: "expense", label: "Hiburan", amount: "1100000" },
  { id: "saved", kind: "saved", label: "Ditabung", amount: "7210000" },
];
export const CASHFLOW_LINKS: FlowLink[] = [
  { source: "salary", target: "hub", value: "18500000" },
  { source: "side", target: "hub", value: "2000000" },
  ...CASHFLOW_NODES.filter((n) => n.kind === "expense" || n.kind === "saved").map((n) => ({ source: "hub", target: n.id, value: n.amount })),
];
