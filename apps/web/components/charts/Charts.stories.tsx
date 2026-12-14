import type { Meta, StoryObj } from "@storybook/nextjs-vite";
import { expect, userEvent, waitFor, within } from "storybook/test";
import { CashflowSankey } from "./CashflowSankey";
import { FanChart } from "./FanChart";
import { NetWorthChart } from "./NetWorthChart";
import { ProjectionChart } from "./ProjectionChart";
import {
  CASHFLOW_LINKS, CASHFLOW_NODES, FAN_BANDS, FAN_EXPECTED, FAN_LABELS, FAN_MONTHS,
  NET_WORTH_POINTS, PROJECTION_MONTHS, PROJECTION_SERIES,
} from "./fixtures";

/** Grafik Kira (visx). Semua warna dari token, jadi ikut dark mode; tooltip muncul saat disentuh/di-hover. */
const meta = {
  title: "Charts",
  parameters: { layout: "padded" },
  decorators: [(Story) => <div className="max-w-2xl rounded-card border border-line bg-surface p-4"><Story /></div>],
} satisfies Meta;
export default meta;
type Story = StoryObj<typeof meta>;

/** Gerakkan pointer ke posisi relatif di area plot (0–1) supaya tooltip muncul. */
async function hoverAt(canvas: HTMLElement, label: RegExp, fx: number) {
  const chart = within(canvas).getByRole("img", { name: label });
  // ParentSize mengukur lebar dulu (debounce 50 ms) sebelum plot dirender.
  const rect = await waitFor(() => {
    const r = chart.querySelector<SVGRectElement>("svg rect[fill='transparent']");
    if (!r) throw new Error("plot belum dirender");
    return r;
  });
  const box = rect.getBoundingClientRect();
  await userEvent.pointer({ target: rect, coords: { clientX: box.left + box.width * fx, clientY: box.top + box.height / 2 } });
}

export const NetWorth: Story = {
  render: () => <NetWorthChart points={NET_WORTH_POINTS} locale="id" ariaLabel="Kekayaan bersih 12 bulan terakhir" todayLabel="Hari ini" />,
  play: async ({ canvasElement }) => {
    await hoverAt(canvasElement, /Kekayaan bersih/, 0);
    await expect(await within(canvasElement).findByText("Rp 148.000.000")).toBeVisible();
  },
};

export const Projection: Story = {
  render: () => (
    <ProjectionChart months={PROJECTION_MONTHS} series={PROJECTION_SERIES} markers={[{ index: 20, label: "KPR" }]} locale="id"
      ariaLabel="Proyeksi dana likuid 10 tahun, dengan dan tanpa KPR" />
  ),
  play: async ({ canvasElement }) => {
    await hoverAt(canvasElement, /Proyeksi dana likuid/, 1);
    const canvas = within(canvasElement);
    await expect(await canvas.findByText("Tanpa skenario")).toBeVisible();
    await expect(canvas.getByText("Desember 2036")).toBeVisible();
  },
};

export const MonteCarloFan: Story = {
  render: () => (
    <FanChart months={FAN_MONTHS} bands={FAN_BANDS} expected={FAN_EXPECTED} labels={FAN_LABELS} locale="id"
      ariaLabel="Rentang dana likuid 10 tahun lagi" />
  ),
  play: async ({ canvasElement }) => {
    await hoverAt(canvasElement, /Rentang dana likuid/, 0.5);
    const canvas = within(canvasElement);
    for (const l of Object.values(FAN_LABELS)) await expect(await canvas.findByText(l)).toBeVisible();
  },
};

export const FanWithoutExpected: Story = {
  name: "Monte Carlo fan (tanpa pembanding)",
  render: () => <FanChart months={FAN_MONTHS} bands={FAN_BANDS} labels={FAN_LABELS} locale="en" ariaLabel="Liquid funds range" />,
};

export const Cashflow: Story = {
  render: () => <CashflowSankey nodes={CASHFLOW_NODES} links={CASHFLOW_LINKS} locale="id" ariaLabel="Arus kas Desember 2026" />,
  play: async ({ canvasElement }) => {
    const canvas = within(canvasElement);
    await expect(await canvas.findByText(/Ditabung/)).toBeInTheDocument();
    await expect(canvas.getByText(/Cicilan/)).toBeInTheDocument();
  },
};
