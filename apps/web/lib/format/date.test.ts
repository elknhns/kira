import { describe, expect, it } from "vitest";
import { formatDate, formatInstantDate, formatMonthLong, nextDayOfMonth, shiftMonth } from "./date";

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

describe("formatInstantDate", () => {
  it("shows the Jakarta calendar date, whatever offset the timestamp carries", () => {
    // 23:30 UTC on 13 Dec is already 14 Dec in Jakarta (UTC+7).
    expect(formatInstantDate("2026-12-13T23:30:00Z", "en")).toBe("Dec 14, 2026");
    expect(formatInstantDate("2026-12-14T06:30:00+07:00", "en")).toBe("Dec 14, 2026");
  });
});

describe("shiftMonth", () => {
  it("melewati batas tahun ke dua arah", () => {
    expect(shiftMonth("2026-12", 1)).toBe("2027-01");
    expect(shiftMonth("2027-01", -1)).toBe("2026-12");
    expect(shiftMonth("2026-06", -18)).toBe("2024-12");
    expect(shiftMonth("2026-06", 0)).toBe("2026-06");
  });
});
