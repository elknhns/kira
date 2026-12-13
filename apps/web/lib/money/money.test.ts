import { describe, expect, it } from "vitest";
import { abs, formatMoney, formatMoneyCompact, formatPercent, isNegative } from "./index";

// Intl memakai spasi tak-putus; disamakan agar perbandingan terbaca.
const plain = (s: string) => s.replace(/[  ]/g, " ");

describe("formatMoney", () => {
  it("formats IDR without decimals in both locales", () => {
    expect(plain(formatMoney("186400000.00", "IDR", "id"))).toBe("Rp 186.400.000");
    expect(plain(formatMoney("186400000.00", "IDR", "en"))).toBe("Rp 186,400,000");
  });

  it("keeps precision beyond 2^53 because the value stays a string", () => {
    expect(plain(formatMoney("90071992547409931", "IDR", "id"))).toBe("Rp 90.071.992.547.409.931");
  });

  it("truncates instead of rounding up fractions of a rupiah", () => {
    expect(plain(formatMoney("999.99", "IDR", "id"))).toBe("Rp 999");
  });

  it("shows two decimals for USD", () => {
    expect(formatMoney("2175", "USD", "en")).toBe("$2,175.00");
  });
});

describe("formatMoneyCompact", () => {
  it("uses Rp in both locales", () => {
    expect(plain(formatMoneyCompact("214900000", "id"))).toBe("Rp 214,9 jt");
    expect(plain(formatMoneyCompact("214900000", "en"))).toBe("Rp 214.9M");
  });
});

describe("string helpers", () => {
  it("detects negatives without converting to number", () => {
    expect(isNegative("-300000.00")).toBe(true);
    expect(isNegative("300000")).toBe(false);
    expect(isNegative("-0.00")).toBe(false);
  });

  it("drops the sign", () => {
    expect(abs("-1500000.00")).toBe("1500000.00");
    expect(abs("42")).toBe("42");
  });

  it("formats server-computed fractions as percent", () => {
    expect(formatPercent("0.1766", "id")).toBe("18%");
    expect(formatPercent("0.1766", "en", 1)).toBe("17.7%");
  });
});
