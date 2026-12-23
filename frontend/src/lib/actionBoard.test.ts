import { describe, expect, it } from "vitest";
import {
  addDays,
  columnOf,
  formatWhen,
  groupByColumn,
  matchesFilters,
  sortForRecord,
} from "./actionBoard";

// Wednesday 18 Nov 2026, 14:30 local time
const now = new Date(2026, 10, 18, 14, 30);

describe("columnOf", () => {
  it.each([
    [null, null, "none"],
    ["2026-11-17", null, "overdue"],
    ["2026-11-17", "23:00", "overdue"],
    ["2026-11-18", "14:29", "overdue"],
    ["2026-11-18", "14:30", "today"],
    ["2026-11-18", null, "today"],
    ["2026-11-18", "09:00:00", "overdue"],
    ["2026-11-19", "08:00", "tomorrow"],
    ["2026-11-20", null, "week"],
    ["2026-11-25", "23:59", "week"],
    ["2026-11-26", null, "later"],
    ["2027-01-05", null, "later"],
  ])("%s %s → %s", (date, time, column) => {
    expect(columnOf({ date, time }, now)).toBe(column);
  });
});

describe("groupByColumn", () => {
  it("sorts by date, all-day first, then time and id", () => {
    const groups = groupByColumn(
      [
        { id: 5, date: "2026-11-21", time: null },
        { id: 4, date: "2026-11-20", time: "10:00" },
        { id: 3, date: "2026-11-20", time: null },
        { id: 2, date: "2026-11-20", time: "09:00" },
        { id: 1, date: "2026-11-20", time: "09:00" },
        { id: 6, date: null, time: null },
      ],
      now,
    );
    expect(groups.week.map((a) => a.id)).toEqual([3, 1, 2, 4, 5]);
    expect(groups.none.map((a) => a.id)).toEqual([6]);
    expect(groups.today).toEqual([]);
  });
});

describe("addDays", () => {
  it.each([
    ["2026-11-30", 1, "2026-12-01"],
    ["2026-12-31", 1, "2027-01-01"],
    ["2026-03-01", -1, "2026-02-28"],
    ["2026-03-28", 2, "2026-03-30"],
  ])("%s + %i → %s", (iso, days, expected) => {
    expect(addDays(iso, days)).toBe(expected);
  });
});

describe("formatWhen", () => {
  it.each([
    [null, null, null],
    ["2026-11-18", "15:00", "сегодня 15:00"],
    ["2026-11-19", null, "завтра"],
    ["2026-11-17", "09:05:00", "вчера 09:05"],
    ["2026-11-28", "10:30", "28 нояб. 10:30"],
    ["2027-01-03", null, "3 янв. 2027 г."],
  ])("%s %s → %s", (date, time, text) => {
    expect(formatWhen(date, time, now)).toBe(text);
  });
});

describe("matchesFilters", () => {
  it.each([
    [{ type: "interview", companyId: 1 }, { types: [], companyIds: [] }, true],
    [
      { type: "interview", companyId: 1 },
      { types: ["other"], companyIds: [] },
      false,
    ],
    [{ type: "other", companyId: null }, { types: [], companyIds: [1] }, false],
    [
      { type: "other", companyId: 2 },
      { types: ["other"], companyIds: [1, 2] },
      true,
    ],
  ])("%j with %j → %s", (action, filters, expected) => {
    expect(matchesFilters(action, filters)).toBe(expected);
  });
});

describe("sortForRecord", () => {
  it("puts open ones by date with undated last, then closed by last change", () => {
    const row = (
      id: number,
      progress: string,
      date: string | null,
      updated: string,
    ) => ({
      id,
      progress,
      date,
      time: null,
      updated_at: updated,
    });
    const sorted = sortForRecord([
      row(1, "done", "2026-11-01", "2026-11-02T10:00:00Z"),
      row(2, "planned", null, "2026-11-01T10:00:00Z"),
      row(3, "in_progress", "2026-11-25", "2026-11-01T10:00:00Z"),
      row(4, "cancelled", "2026-11-05", "2026-11-06T10:00:00Z"),
      row(5, "planned", "2026-11-20", "2026-11-01T10:00:00Z"),
    ]);
    expect(sorted.map((a) => a.id)).toEqual([5, 3, 2, 4, 1]);
  });
});
