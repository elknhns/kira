import { describe, expect, it } from "vitest";
import { extractNumbers, unverifiedNumbers } from "./numbers";

const values = (text: string, locale: "id" | "en") => extractNumbers(text, locale).map((f) => f.value);

describe("extractNumbers", () => {
  it("reads Indonesian grouping, decimals and scale words", () => {
    expect(values("Rp 191.056.449 dan Rp 1,25 M serta 6,3 jt", "id")).toEqual([191_056_449, 1_250_000_000, 6_300_000]);
  });

  it("reads English grouping and scale words", () => {
    expect(values("Rp 191,056,449, Rp 1.25 billion and IDR 6.3M", "en")).toEqual([191_056_449, 1_250_000_000, 6_300_000]);
  });

  it("keeps percents and skips small counts and years", () => {
    const found = extractNumbers("Dalam 3 bulan, tahun 2029, rasio 18% dan 2,5 persen", "id");
    expect(found.map((f) => [f.value, f.percent])).toEqual([[18, true], [2.5, true]]);
  });

  it("treats a single non-grouping separator as a decimal point", () => {
    expect(values("return 7.5%", "id")).toEqual([7.5]);
  });
});

describe("unverifiedNumbers", () => {
  const tool = [{ net_worth: "191056449.0000", installment_ratio: "0.1812", kpr: { price: 1_250_000_000, monthly: 9_120_456.7 } }];

  it("accepts rounded figures and fractions shown as percents", () => {
    const answer = "Kekayaan bersihmu Rp 191 juta (tepatnya Rp 191.056.449). Rasio cicilan 18%, rumah Rp 1,3 M, angsuran ±Rp 9,1 jt.";
    expect(unverifiedNumbers(answer, tool, "", "id")).toEqual([]);
  });

  it("flags figures that are not in the tool data", () => {
    expect(unverifiedNumbers("Kamu bisa menabung Rp 12 juta per bulan dengan return 10%.", tool, "", "id"))
      .toEqual(["Rp 12 juta", "10%"]);
  });

  it("accepts numbers the user wrote", () => {
    expect(unverifiedNumbers("Kalau nabung Rp 8 juta sebulan…", tool, "kalau aku nabung 8 jt sebulan?", "id")).toEqual([]);
  });

  it("does not let a rounded figure stand in for a different one", () => {
    expect(unverifiedNumbers("Net worth Rp 200 juta", tool, "", "id")).toEqual(["Rp 200 juta"]);
  });
});
