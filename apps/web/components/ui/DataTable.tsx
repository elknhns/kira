/** Tabel alternatif untuk grafik (a11y + "Lihat sebagai tabel"). */
export function DataTable({ summary, caption, head, rows }: {
  summary: string;
  caption: string;
  head: string[];
  rows: (string | React.ReactNode)[][];
}) {
  return (
    <details className="group text-sm">
      <summary className="flex min-h-11 cursor-pointer list-none items-center gap-1 font-bold text-primary [&::-webkit-details-marker]:hidden">
        <span className="transition-transform group-open:rotate-90" aria-hidden>›</span>
        {summary}
      </summary>
      <div className="overflow-x-auto">
        <table className="w-full min-w-[20rem] border-collapse text-left">
          <caption className="sr-only">{caption}</caption>
          <thead>
            <tr className="border-b border-line text-xs text-muted">
              {head.map((h, i) => (
                <th key={h} scope="col" className={`py-2 font-semibold ${i > 0 ? "text-right" : ""}`}>{h}</th>
              ))}
            </tr>
          </thead>
          <tbody className="tabular">
            {rows.map((r, i) => (
              <tr key={i} className="border-b border-line/60 last:border-0">
                {r.map((c, j) =>
                  j === 0 ? <th key={j} scope="row" className="py-2 font-semibold">{c}</th> : <td key={j} className="py-2 text-right">{c}</td>,
                )}
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </details>
  );
}
