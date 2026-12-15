import type { CsvMapping } from "@kira/api-client";

const DATE = /^(tanggal|tgl|date|transaction date|tanggal transaksi|posting date|tgl\.? transaksi)$/;
const DESC = /^(keterangan|deskripsi|description|uraian|remark|remarks|details?|catatan|narasi)/;
const AMOUNT = /^(jumlah|nominal|amount|mutasi|nilai)/;
const DEBIT = /^(debet|debit|db|keluar|withdrawal|pengeluaran)/;
const CREDIT = /^(kredit|credit|cr|masuk|deposit|pemasukan)/;

const norm = (s: string) => s.trim().toLowerCase().replace(/\s+/g, " ");

/**
 * Tebak pemetaan kolom dari baris contoh: cari baris judul (ada kolom tanggal & keterangan),
 * lalu kenali nama kolomnya. Hasilnya hanya awal; user tetap bisa mengubah di editor kolom.
 */
export function guessMapping(sample: string[][]): CsvMapping {
  const header = sample.findIndex((row) => row.some((c) => DATE.test(norm(c))) && row.some((c) => DESC.test(norm(c))));
  if (header < 0) return { skip_rows: 0, date_format: "dmy" };
  const cols = sample[header].map(norm);
  const find = (re: RegExp) => {
    const i = cols.findIndex((c) => re.test(c));
    return i < 0 ? undefined : i;
  };
  const m: CsvMapping = { skip_rows: header + 1, date_col: find(DATE), desc_cols: [find(DESC)!], date_format: "dmy" };
  const amount = find(AMOUNT);
  const debit = find(DEBIT);
  const credit = find(CREDIT);
  if (amount !== undefined) {
    m.amount_col = amount;
    // KlikBCA: kolom DB/CR tanpa judul tepat di sebelah Jumlah.
    const next = sample.slice(header + 1).map((r) => norm(r[amount + 1] ?? ""));
    if (next.some((v) => v === "db" || v === "cr")) m.sign_col = amount + 1;
  } else if (debit !== undefined && credit !== undefined) {
    m.debit_col = debit;
    m.credit_col = credit;
  }
  // Tanggal tanpa tahun (mis. "01/11") → format dm.
  const firstDate = sample[header + 1]?.[m.date_col ?? 0] ?? "";
  if (/^\d{1,2}[/-]\d{1,2}$/.test(firstDate.trim())) m.date_format = "dm";
  else if (/^\d{4}[/-]/.test(firstDate.trim())) m.date_format = "ymd";
  return m;
}

/** Pemetaan cukup untuk membaca baris (sama dengan Mapping.Complete di Go). */
export function complete(m: CsvMapping): boolean {
  const amount = m.amount_col !== undefined || (m.debit_col !== undefined && m.credit_col !== undefined);
  return m.date_col !== undefined && (m.desc_cols?.length ?? 0) > 0 && amount;
}
