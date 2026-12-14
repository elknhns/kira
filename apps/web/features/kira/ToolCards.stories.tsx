import type { Meta, StoryObj } from "@storybook/nextjs-vite";
import { expect, within } from "storybook/test";
import { HealthCard } from "./ToolCards";

type HealthView = Parameters<typeof HealthCard>[0]["view"];

// Respons GET /v1/reports/health untuk Raka (seed lokal, 14 Des 2026).
const RAKA: HealthView = {
  as_of: "2026-12-14",
  currency: "IDR",
  checks: [
    { id: "emergency_fund", unit: "months", value: "12.1854", numerator: "146956449.8614", denominator: "12060000.0000", ok_threshold: "6", warn_threshold: "3", higher_is_better: true, zone: "ok" },
    { id: "installment_ratio", unit: "ratio", value: "0.1766", numerator: "3240000.0000", denominator: "18345678.0000", ok_threshold: "0.3", warn_threshold: "0.35", higher_is_better: false, zone: "ok" },
    { id: "savings_rate", unit: "ratio", value: "0.3426", numerator: "6285678.0000", denominator: "18345678.0000", ok_threshold: "0.2", warn_threshold: "0.1", higher_is_better: true, zone: "ok" },
    { id: "credit_utilization", unit: "ratio", value: "0.2433", numerator: "7300000.0000", denominator: "30000000.0000", ok_threshold: "0.3", warn_threshold: "0.5", higher_is_better: false, zone: "ok" },
  ],
} as HealthView;

// Variasi: setiap zona muncul, dan satu cek tanpa nilai (penyebut nol).
const STRESSED: HealthView = {
  ...RAKA,
  checks: [
    { ...RAKA.checks[0], value: "2.4", zone: "danger" },
    { ...RAKA.checks[1], value: "0.32", zone: "warn" },
    { ...RAKA.checks[2], value: "0.15", zone: "warn" },
    { ...RAKA.checks[3], value: null, zone: null },
  ],
} as HealthView;

/** Kartu yang muncul di chat Kira dari hasil tool `get_financial_health`. */
const meta = {
  title: "Kira/HealthCard",
  component: HealthCard,
  parameters: { layout: "padded" },
  decorators: [(Story) => <div className="max-w-md"><Story /></div>],
} satisfies Meta<typeof HealthCard>;
export default meta;
type Story = StoryObj<typeof meta>;

export const AllOk: Story = {
  args: { view: RAKA, locale: "id" },
  play: async ({ canvasElement }) => {
    const canvas = within(canvasElement);
    await expect(canvas.getAllByText("Aman")).toHaveLength(4);
    await expect(canvas.getByText("18%")).toBeVisible();
  },
};

export const MixedZones: Story = {
  args: { view: STRESSED, locale: "id" },
  play: async ({ canvasElement }) => {
    const canvas = within(canvasElement);
    await expect(canvas.getAllByText("Waspada")).toHaveLength(2);
    await expect(canvas.getByText("–")).toBeVisible();
  },
};

export const English: Story = { args: { view: RAKA, locale: "en" }, globals: { locale: "en" } };
