import { describe, expect, it } from "vitest";
import { detectLanguage } from "./language";

describe("detectLanguage", () => {
  it("tells Indonesian and English answers apart", () => {
    expect(detectLanguage("DP rumah kamu tercapai sekitar Agustus 2028, dengan asumsi nabung Rp 6,3 juta per bulan.")).toBe("id");
    expect(detectLanguage("Your down payment is reached in August 2028 if you save Rp 6.3 million a month.")).toBe("en");
  });
  it("is unsure on very short text", () => {
    expect(detectLanguage("Rp 191 juta")).toBe("unknown");
  });
});
