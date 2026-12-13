import { describe, expect, it } from "vitest";
import { formatDate, formatMonthLong, nextDayOfMonth } from "./date";

describe("formatDate", () => {
  it("does not shift API dates by the viewer's time zone", () => {
    expect(formatDate("2026-12-01", "en", { day: "numeric", month: "short" })).toBe("Dec 1");
    expect(formatMonthLong("2026-11", "id")).toBe("November 2026");
  });
});

describe("nextDayOfMonth", () => {
  it("returns this month when the day is still ahead", () => {
    expect(nextDayOfMonth(15, "2026-12-13")).toBe("2026-12-15");
  });

  it("rolls over to next month (and year) once the day has passed", () => {
    expect(nextDayOfMonth(3, "2026-12-13")).toBe("2027-01-03");
  });

  it("treats today as still due", () => {
    expect(nextDayOfMonth(13, "2026-12-13")).toBe("2026-12-13");
  });
});
