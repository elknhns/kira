// Post-check guardrail (TD §8.3): setiap angka uang/persen di jawaban AI harus berasal dari output
// tool giliran itu (atau dari pesan user). Angka yang tidak ditemukan dilaporkan ke UI sebagai
// peringatan, bukan dihapus: jawaban tetap terbaca, tapi user tahu angka mana yang belum terverifikasi.
//
// Yang diperiksa: nominal bermata uang (Rp, IDR, US$, $), angka bersatuan (rb, jt, M, miliar,
// million, k, …), persen, dan angka polos ≥ 1.000. Angka kecil polos (jumlah bulan, "2 skenario")
// dan tahun (2029) tidak diperiksa: terlalu banyak alarm palsu untuk nilai yang kecil risikonya.

export type CheckLocale = "id" | "en";

type Found = { text: string; value: number; tolerance: number; percent: boolean };

const SCALE: Record<CheckLocale, Record<string, number>> = {
  id: { rb: 1e3, ribu: 1e3, jt: 1e6, juta: 1e6, m: 1e9, miliar: 1e9, milyar: 1e9, t: 1e12, triliun: 1e12 },
  en: { k: 1e3, thousand: 1e3, m: 1e6, mn: 1e6, million: 1e6, b: 1e9, bn: 1e9, billion: 1e9, t: 1e12, trillion: 1e12 },
};

// Grup: 1 mata uang (opsional) · 2 angka · 3 satuan (opsional) · 4 persen (opsional).
const NUMBER = /(Rp\.?|IDR|US\$|USD|\$)?\s?(\d[\d.,]*\d|\d)(?:\s?(?!persen\b|percent\b)([A-Za-z]+)\b)?\s?(%|persen\b|percent\b)?/g;

/** Angka dari teks dalam format locale: "1.250.000,5" (id) atau "1,250,000.5" (en). */
function parseNumber(raw: string, locale: CheckLocale): { value: number; decimals: number } | null {
  const [group, dec] = locale === "id" ? [".", ","] : [",", "."];
  let s = raw;
  // Format locale lain kadang muncul (mis. model menulis 7.5% di jawaban Indonesia): satu pemisah
  // yang tidak diikuti tepat 3 digit dianggap desimal.
  const parts = s.split(group);
  const groupedOk = parts.length === 1 || parts.slice(1).every((p) => /^\d{3}(?:[.,]\d+)?$/.test(p));
  if (!groupedOk && parts.length === 2 && !s.includes(dec)) s = parts.join(dec);
  else s = s.split(group).join("");
  const [int, frac = ""] = s.split(dec);
  if (!/^\d+$/.test(int) || (frac && !/^\d+$/.test(frac))) return null;
  return { value: Number(`${int}.${frac || "0"}`), decimals: frac.length };
}

export function extractNumbers(text: string, locale: CheckLocale): Found[] {
  const out: Found[] = [];
  for (const m of text.matchAll(NUMBER)) {
    const [, cur, num, unit, pct] = m;
    const parsed = parseNumber(num, locale);
    if (!parsed) continue;
    const scale = unit ? SCALE[locale][unit.toLowerCase()] ?? SCALE[locale === "id" ? "en" : "id"][unit.toLowerCase()] : undefined;
    const percent = Boolean(pct);
    const value = parsed.value * (scale ?? 1);
    if (!cur && !scale && !percent) {
      if (value < 1000) continue; // hitungan kecil
      if (/^(19|20|21)\d\d$/.test(num)) continue; // tahun
    }
    // Setengah satuan digit terakhir: "1,3 M" boleh mewakili 1.250.000.000 ± 50 jt.
    const tolerance = 0.5 * 10 ** -parsed.decimals * (scale ?? 1);
    out.push({ text: m[0].trim(), value, tolerance, percent });
  }
  return out;
}

/** Semua angka dalam nilai JSON (angka, string angka "191056449.0000", dan bulan "2029-03"). */
export function collectKnown(value: unknown, into: number[] = []): number[] {
  if (typeof value === "number" && Number.isFinite(value)) into.push(value);
  else if (typeof value === "string") {
    if (/^-?\d+(\.\d+)?$/.test(value)) into.push(Number(value));
  } else if (Array.isArray(value)) value.forEach((v) => collectKnown(v, into));
  else if (value && typeof value === "object") Object.values(value).forEach((v) => collectKnown(v, into));
  return into;
}

function matches(f: Found, known: number[]): boolean {
  const close = (a: number, b: number) => Math.abs(a - b) <= Math.max(f.tolerance, Math.abs(b) * 0.005, 0.5);
  return known.some((k) => {
    const abs = Math.abs(k);
    if (f.percent) return close(f.value, abs * 100) || close(f.value, abs);
    return close(f.value, abs);
  });
}

/** Angka di jawaban yang tidak ada di data tool maupun pesan user (urut kemunculan, tanpa duplikat). */
export function unverifiedNumbers(answer: string, toolData: unknown[], userText: string, locale: CheckLocale): string[] {
  const known = collectKnown(toolData);
  for (const f of extractNumbers(userText, locale)) known.push(f.percent ? f.value / 100 : f.value);
  const out: string[] = [];
  for (const f of extractNumbers(answer, locale)) {
    if (!matches(f, known) && !out.includes(f.text)) out.push(f.text);
  }
  return out;
}
