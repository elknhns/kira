import { describe, expect, it } from "vitest";
import { stripQuery } from "./analytics";

describe("stripQuery", () => {
  it("membuang query dan hash, path tetap", () => {
    const e = stripQuery({ type: "pageview", url: "https://kira.test/id/simulate?income=12000000&rate=6#fan" });
    expect(e.url).toBe("https://kira.test/id/simulate");
  });
});
