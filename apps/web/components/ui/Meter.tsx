/**
 * Batang progres dari pecahan desimal string ("0.2200"), tanpa mengubahnya ke number:
 * lebarnya dihitung CSS lewat calc(). Label wajib karena warna saja tidak cukup (TD §11).
 */
export function Meter({ fraction, label, tone = "primary", onDark = false }: {
  fraction: string;
  label: string;
  tone?: "primary" | "mint" | "danger";
  onDark?: boolean;
}) {
  const fill = { primary: "bg-primary", mint: "bg-mint", danger: "bg-danger" }[tone];
  return (
    <div role="img" aria-label={label} className={`h-2 w-full overflow-hidden rounded-full ${onDark ? "bg-white/15" : "bg-line"}`}>
      <div className={`h-full rounded-full ${fill}`} style={{ width: `clamp(0%, calc(${fraction} * 100%), 100%)` }} />
    </div>
  );
}
