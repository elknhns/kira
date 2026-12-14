import type { Meta, StoryObj } from "@storybook/nextjs-vite";
import { expect, userEvent, within } from "storybook/test";
import { THEME_KEY } from "./theme";
import { ThemeToggle } from "./ThemeToggle";

const meta = {
  title: "Theme/ThemeToggle",
  component: ThemeToggle,
  parameters: { layout: "padded" },
  beforeEach: () => {
    localStorage.removeItem(THEME_KEY);
    return () => localStorage.removeItem(THEME_KEY);
  },
} satisfies Meta<typeof ThemeToggle>;
export default meta;
type Story = StoryObj<typeof meta>;

export const Cycles: Story = {
  play: async ({ canvasElement }) => {
    const button = within(canvasElement).getByRole("button", { name: /^Tema:/ });
    await expect(button).toHaveAccessibleName("Tema: Ikuti sistem. Ganti ke Terang");
    await userEvent.click(button);
    await expect(document.documentElement).toHaveAttribute("data-theme", "light");
    await userEvent.click(button);
    await expect(document.documentElement).toHaveAttribute("data-theme", "dark");
    await expect(localStorage.getItem(THEME_KEY)).toBe("dark");
    await expect(button).toHaveAccessibleName("Tema: Gelap. Ganti ke Ikuti sistem");
  },
};
