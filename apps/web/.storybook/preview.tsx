import type { Preview } from "@storybook/nextjs-vite";
import { withThemeByDataAttribute } from "@storybook/addon-themes";
import { NextIntlClientProvider } from "next-intl";
import id from "../messages/id.json";
import en from "../messages/en.json";
import "../app/globals.css";
import "./preview.css";

const MESSAGES = { id, en };

const preview: Preview = {
  globalTypes: {
    locale: {
      description: "Bahasa",
      toolbar: { title: "Bahasa", icon: "globe", items: [{ value: "id", title: "Indonesia" }, { value: "en", title: "English" }], dynamicTitle: true },
    },
  },
  initialGlobals: { locale: "id" },
  decorators: [
    // Tema memakai atribut yang sama dengan app (data-theme di <html>), jadi token dark ikut terpakai.
    withThemeByDataAttribute({ themes: { light: "light", dark: "dark" }, defaultTheme: "light", attributeName: "data-theme" }),
    (Story, { globals }) => {
      const locale = (globals.locale ?? "id") as keyof typeof MESSAGES;
      return (
        <NextIntlClientProvider locale={locale} messages={MESSAGES[locale]} timeZone="Asia/Jakarta">
          <div className="bg-bg p-4 text-text">
            <Story />
          </div>
        </NextIntlClientProvider>
      );
    },
  ],
  parameters: {
    layout: "fullscreen",
    nextjs: { appDirectory: true },
    // Pelanggaran aksesibilitas membuat test story gagal (sama dengan axe di Playwright).
    a11y: { test: "error" },
    controls: { matchers: { color: /(background|color)$/i } },
  },
};

export default preview;
