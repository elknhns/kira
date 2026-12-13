import { describe, expect, it } from "vitest";
import { spreadLabels } from "./labels";

describe("spreadLabels", () => {
  it("leaves labels that already have room alone", () => {
    expect(spreadLabels([20, 80, 140], 30, 0, 200)).toEqual([20, 80, 140]);
  });

  it("pushes crowded labels apart", () => {
    expect(spreadLabels([50, 52, 54], 30, 0, 200)).toEqual([50, 80, 110]);
  });

  it("shifts everything up when the last label would overflow", () => {
    expect(spreadLabels([150, 160, 170], 30, 0, 180)).toEqual([120, 150, 180]);
  });
});
