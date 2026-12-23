import { describe, expect, it } from "vitest";
import {
  joinMoment,
  offsetAmount,
  offsetMinutes,
  offsetUnit,
  splitMoment,
  splitOffset,
} from "./reminders";

describe("splitOffset", () => {
  it.each([
    [0, { amount: 0, unit: "minutes" }],
    [45, { amount: 45, unit: "minutes" }],
    [90, { amount: 90, unit: "minutes" }],
    [120, { amount: 2, unit: "hours" }],
    [1440, { amount: 1, unit: "days" }],
    [2880, { amount: 2, unit: "days" }],
  ])("%i", (minutes, expected) => {
    expect(splitOffset(minutes)).toEqual(expected);
  });
});

describe("an offset in the unit the user picked", () => {
  it.each([
    [2, "days", 2880],
    [1.5, "hours", 90],
    [0, "days", 0],
    [-3, "days", 0],
    [1.4, "minutes", 1],
  ] as const)("%d %s is %i minutes", (amount, unit, minutes) => {
    expect(offsetMinutes(amount, unit)).toBe(minutes);
  });

  it.each([
    [2880, "days", 2],
    [2160, "days", 1.5],
    [80, "hours", 1.33],
    [0, "hours", 0],
  ] as const)("%i minutes in %s show as %d", (minutes, unit, amount) => {
    expect(offsetAmount(minutes, unit)).toBe(amount);
  });

  it("the unit stays for the value it was picked with", () => {
    const picked = { minutes: 0, unit: "days" } as const;
    expect(offsetUnit(picked, 0)).toBe("days");
    expect(offsetUnit(picked, 120)).toBe("hours");
  });
});

describe("the date and the time of an exact reminder", () => {
  it.each([
    ["2026-12-01 10:30", { date: "2026-12-01", time: "10:30" }],
    [" 10:30", { date: "", time: "10:30" }],
    ["2026-12-01 ", { date: "2026-12-01", time: "" }],
  ])("%j", (at, moment) => {
    expect(splitMoment(at)).toEqual(moment);
    expect(joinMoment(moment)).toBe(at);
  });
});
