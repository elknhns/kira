import type { ComponentProps } from "react";

export function Card({ className = "", ...props }: ComponentProps<"section">) {
  return <section className={`rounded-card bg-surface p-5 ${className}`} {...props} />;
}

export function SectionTitle({ className = "", ...props }: ComponentProps<"h2">) {
  return <h2 className={`text-lg font-extrabold ${className}`} {...props} />;
}

export function PageTitle({ className = "", ...props }: ComponentProps<"h1">) {
  return <h1 className={`text-2xl font-extrabold tracking-tight ${className}`} {...props} />;
}

export function ErrorNote({ children }: { children: React.ReactNode }) {
  return (
    <p role="alert" className="rounded-card bg-surface p-5 text-sm text-danger">
      {children}
    </p>
  );
}
