import { AppShell } from "@/components/nav/AppShell";

export default function AppLayout({ children }: LayoutProps<"/[locale]">) {
  return <AppShell>{children}</AppShell>;
}
