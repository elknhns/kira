import { useState } from "react";
import type { Meta, StoryObj } from "@storybook/nextjs-vite";
import { expect, fireEvent, userEvent, within } from "storybook/test";
import { Card, ErrorNote, SectionTitle } from "./Card";
import { DataTable } from "./DataTable";
import { Meter } from "./Meter";
import { Slider } from "./Slider";
import { ZoneBadge } from "./ZoneBadge";

/** Komponen dasar. Status selalu teks + warna (TD §11), target sentuh ≥ 44 px. */
const meta = { title: "UI", parameters: { layout: "padded" } } satisfies Meta;
export default meta;
type Story = StoryObj<typeof meta>;

export const Zones: Story = {
  render: () => (
    <div className="flex gap-2">
      <ZoneBadge zone="ok" label="Aman" />
      <ZoneBadge zone="warn" label="Waspada" />
      <ZoneBadge zone="danger" label="Bahaya" />
    </div>
  ),
};

export const Meters: Story = {
  render: () => (
    <div className="flex max-w-sm flex-col gap-4">
      <Meter fraction="0.42" label="Dana darurat 42% dari target" />
      <Meter fraction="0.9" label="Pemakaian amplop 90%" tone="danger" />
      <div className="rounded-hero bg-hero p-4"><Meter fraction="0.65" label="DP rumah 65%" tone="mint" onDark /></div>
    </div>
  ),
};

function SavingSlider() {
  const [v, setV] = useState(6_000_000);
  return (
    <Slider label="Tabungan per bulan" valueText={`Rp ${v.toLocaleString("id-ID")}`} hint="Digeser dengan jari atau panah keyboard."
      value={v} min={0} max={20_000_000} step={500_000} onChange={setV} />
  );
}

export const SliderValueText: Story = {
  name: "Slider",
  render: () => <div className="max-w-sm"><SavingSlider /></div>,
  // Input range native: geser & panah keyboard ditangani browser. Yang dites: teks yang dibaca
  // screen reader (aria-valuetext) dan teks yang terlihat ikut berubah.
  play: async ({ canvasElement }) => {
    const canvas = within(canvasElement);
    const slider = canvas.getByRole("slider", { name: "Tabungan per bulan" });
    await fireEvent.change(slider, { target: { value: "1000000" } });
    await expect(slider).toHaveAttribute("aria-valuetext", "Rp 1.000.000");
    await expect(canvas.getByText("Rp 1.000.000", { selector: "output" })).toBeVisible();
  },
};

export const CardWithTable: Story = {
  render: () => (
    <Card className="max-w-md">
      <SectionTitle>Cicilan aktif</SectionTitle>
      <DataTable summary="Lihat sebagai tabel" caption="Cicilan aktif" head={["Nama", "Per bulan", "Sisa"]}
        rows={[["KTA", "Rp 2.100.000", "14 bln"], ["Laptop 0%", "Rp 1.540.000", "5 bln"]]} />
    </Card>
  ),
  play: async ({ canvasElement }) => {
    const canvas = within(canvasElement);
    await userEvent.click(canvas.getByText("Lihat sebagai tabel"));
    await expect(canvas.getByRole("table", { name: "Cicilan aktif" })).toBeVisible();
  },
};

export const ErrorMessage: Story = {
  render: () => <ErrorNote>Data akun belum bisa dimuat. Coba muat ulang sebentar lagi.</ErrorNote>,
};
