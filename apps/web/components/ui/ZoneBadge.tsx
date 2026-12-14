export type Zone = "ok" | "warn" | "danger";

const STYLE: Record<Zone, string> = {
  ok: "bg-ok-bg text-ok-fg",
  warn: "bg-warn-bg text-warn-fg",
  danger: "bg-danger-bg text-danger",
};

/** Status selalu berupa teks + warna, tidak hanya warna. */
export function ZoneBadge({ zone, label }: { zone: Zone; label: string }) {
  return <span className={`w-fit shrink-0 self-start whitespace-nowrap rounded-full px-2.5 py-1 text-xs font-bold ${STYLE[zone]}`}>{label}</span>;
}
