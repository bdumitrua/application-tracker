import { describe, expect, it } from "vitest";
import {
  actionsView,
  CALENDAR_WIDTH,
  calendarWidthAt,
  clampCalendarWidth,
  parseCalendarWidth,
} from "./actionsLayout";

describe("actionsView", () => {
  it.each([
    ["board", true, "board"],
    ["calendar", true, "calendar"],
    ["split", true, "split"],
    ["calendar", false, "calendar"],
    ["split", false, "board"],
    ["unknown", true, "board"],
    [undefined, true, "board"],
  ] as const)("%s on wide=%s shows %s", (stored, isWide, expected) => {
    expect(actionsView(stored, isWide)).toBe(expected);
  });
});

describe("clampCalendarWidth", () => {
  it.each([
    [10, CALENDAR_WIDTH.min],
    [45, 45],
    [90, CALENDAR_WIDTH.max],
    [44.4, 44],
  ])("%s becomes %s", (value, expected) => {
    expect(clampCalendarWidth(value)).toBe(expected);
  });
});

describe("calendarWidthAt", () => {
  it("measures the calendar from the pointer to the right edge", () => {
    expect(calendarWidthAt(700, { left: 100, width: 1000 })).toBe(40);
  });

  it("keeps the width within the limits", () => {
    expect(calendarWidthAt(1050, { left: 100, width: 1000 })).toBe(
      CALENDAR_WIDTH.min,
    );
  });
});

describe("parseCalendarWidth", () => {
  it.each([
    ["50", 50],
    ["99", CALENDAR_WIDTH.max],
    ["abc", CALENDAR_WIDTH.initial],
    [undefined, CALENDAR_WIDTH.initial],
  ])("%s becomes %s", (stored, expected) => {
    expect(parseCalendarWidth(stored)).toBe(expected);
  });
});
