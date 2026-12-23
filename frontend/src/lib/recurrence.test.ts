import { describe, expect, it } from "vitest";
import {
  normalizeRecurrence,
  recurrenceSummary,
  weekdayOf,
} from "./recurrence";
import type { Recurrence } from "./types";

const rule = (patch: Partial<Recurrence>): Recurrence => ({
  frequency: "weekly",
  interval: 1,
  weekdays: [],
  ends: "never",
  until: null,
  count: null,
  ...patch,
});

describe("weekdayOf", () => {
  it.each([
    ["2026-11-16", 1],
    ["2026-11-18", 3],
    ["2026-11-22", 7],
  ])("%s → %i", (iso, day) => {
    expect(weekdayOf(iso)).toBe(day);
  });
});

describe("recurrenceSummary", () => {
  it.each([
    [rule({ frequency: "daily" }), "Каждый день"],
    [rule({ frequency: "daily", interval: 3 }), "Каждые 3 дня"],
    [rule({ weekdays: [3, 1] }), "Каждую неделю: пн, ср"],
    [rule({ interval: 2, weekdays: [5] }), "Каждые 2 недели: пт"],
    [rule({ frequency: "monthly", interval: 5 }), "Каждые 5 месяцев"],
    [
      rule({ frequency: "monthly", ends: "until", until: "2026-12-31" }),
      "Каждый месяц, до 31 дек. 2026 г.",
    ],
    [
      rule({ frequency: "daily", ends: "count", count: 2 }),
      "Каждый день, 2 раза",
    ],
  ])("%j → %s", (input, text) => {
    expect(recurrenceSummary(input)).toBe(text);
  });
});

describe("normalizeRecurrence", () => {
  it("keeps only the fields of the frequency and the end", () => {
    expect(
      normalizeRecurrence(
        rule({
          frequency: "daily",
          interval: 0,
          weekdays: [2],
          ends: "count",
          until: "2026-12-01",
          count: 4,
          occurrence: 3,
        }),
      ),
    ).toEqual({
      frequency: "daily",
      interval: 1,
      weekdays: [],
      ends: "count",
      until: null,
      count: 4,
    });
  });
});
