import { describe, expect, it } from "vitest";
import { complete, guessMapping } from "./guess";

describe("guessMapping", () => {
  it("mengenali ekspor KlikBCA (judul di baris 5, kolom DB/CR tanpa nama, tanggal tanpa tahun)", () => {
    const sample = [
      ["No. rekening :", "0000000000"],
      ["Nama :", "UJI"],
      ["Periode :", "01/11/2026 - 15/12/2026"],
      ["", ""],
      ["Tanggal Transaksi", "Keterangan", "Cabang", "Jumlah", "", "Saldo"],
      ["01/11", "TRSF E-BANKING DB KOPI", "0000", "25,000.00", "DB", "1,000,000.00"],
    ];
    const m = guessMapping(sample);
    expect(m).toEqual({ skip_rows: 5, date_col: 0, desc_cols: [1], amount_col: 3, sign_col: 4, date_format: "dm" });
    expect(complete(m)).toBe(true);
  });

  it("mengenali kolom debet & kredit terpisah", () => {
    const m = guessMapping([["Tanggal", "Keterangan", "Debet", "Kredit", "Saldo"], ["2026-11-03", "Belanja", "125.500,00", "", "1"]]);
    expect(m).toMatchObject({ skip_rows: 1, date_col: 0, desc_cols: [1], debit_col: 2, credit_col: 3, date_format: "ymd" });
    expect(m.amount_col).toBeUndefined();
  });

  it("tanpa baris judul: pemetaan kosong, user memilih sendiri", () => {
    const m = guessMapping([["01/11/2026", "Kopi", "-25000"]]);
    expect(complete(m)).toBe(false);
  });
});
