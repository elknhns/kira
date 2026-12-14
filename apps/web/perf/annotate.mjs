// Ubah hasil `lhci assert` (.lighthouseci/assertion-results.json) jadi anotasi GitHub Actions,
// supaya assertion yang gagal terlihat di halaman run (dan lewat API publik) tanpa membuka log.
// Dipanggil CI setelah langkah Lighthouse, juga saat langkah itu gagal.
import { existsSync, readFileSync } from "node:fs";

const FILE = ".lighthouseci/assertion-results.json";

/**
 * Satu assertion lhci, mis.:
 * { url: "http://localhost:3000/id", auditId: "largest-contentful-paint", name: "maxNumericValue",
 *   operator: "<=", expected: 2500, actual: 3756.7, values: [3756.7], level: "error", passed: false }
 * `auditProperty` hanya ada untuk `categories:*` dan `resource-summary:*`. Dengan
 * aggregationMethod "median-run", `values` cuma berisi run median; tanpa itu, semua run.
 */
export function format(r) {
  const unit = unitFor(r);
  const page = new URL(r.url).pathname;
  const values = r.values ?? [];
  const runs = values.length > 1 ? values.map(unit).join(", ") : "";
  return {
    title: `${page} · ${r.auditId}`,
    message: `${unit(r.actual)} (budget ${r.operator} ${unit(r.expected)})` + (runs ? `. Per run: ${runs}` : ""),
  };
}

/** Satuan yang bisa dibaca manusia, sesuai audit yang dinilai. */
function unitFor(r) {
  if (r.auditId.startsWith("categories")) return (x) => `${Math.round(x * 100)}`;
  if (r.auditId.startsWith("resource-summary")) return (x) => `${Math.round(x / 1000)} KB`;
  if (r.auditId === "cumulative-layout-shift") return (x) => x.toFixed(3);
  // LCP, TBT, FCP, dst.: milidetik dari Lighthouse.
  if (/NumericValue$/.test(r.name ?? "")) return (x) => (x >= 1000 ? `${(x / 1000).toFixed(1)} s` : `${Math.round(x)} ms`);
  return (x) => String(x);
}

// Karakter yang punya arti di workflow command harus di-escape (lihat dokumentasi GitHub Actions).
const esc = (s) => String(s).replace(/%/g, "%25").replace(/\r/g, "%0D").replace(/\n/g, "%0A");
const escProp = (s) => esc(s).replace(/:/g, "%3A").replace(/,/g, "%2C");

if (!existsSync(FILE)) {
  console.log(`${FILE} tidak ada: Lighthouse belum sempat menilai (lihat log langkah sebelumnya).`);
} else {
  const failed = JSON.parse(readFileSync(FILE, "utf8")).filter((r) => !r.passed);
  for (const r of failed) {
    const { title, message } = format(r);
    const cmd = r.level === "error" ? "error" : "warning";
    console.log(`::${cmd} title=${escProp(title)}::${esc(message)}`);
  }
  console.log(failed.length ? `${failed.length} assertion Lighthouse tidak lolos.` : "Semua assertion Lighthouse lolos.");
}
