import { describe, expect, it } from "vitest";
import { splitOffset } from "./reminders";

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
