import type { StorybookConfig } from "@storybook/nextjs-vite";
import tailwindcss from "@tailwindcss/vite";

// Storybook untuk komponen UI & grafik (TD §3, minggu 7). Story ditulis di samping komponennya.
const config: StorybookConfig = {
  stories: ["../components/**/*.stories.tsx", "../features/**/*.stories.tsx"],
  addons: ["@storybook/addon-a11y", "@storybook/addon-themes", "@storybook/addon-vitest"],
  framework: { name: "@storybook/nextjs-vite", options: {} },
  core: { disableTelemetry: true },
  // Next.js memakai @tailwindcss/turbopack; di Vite plugin Tailwind ditambahkan di sini.
  viteFinal: (vite) => ({ ...vite, plugins: [...(vite.plugins ?? []), tailwindcss()] }),
};

export default config;
