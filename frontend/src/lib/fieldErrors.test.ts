import { describe, expect, it } from "vitest";
import { errorAt } from "./fieldErrors";

describe("errorAt", () => {
  const errors = {
    "field_values.12": "twelve",
    "reminders.1.offset_minutes": "too far",
  };
  it.each([
    ["field_values.12", "twelve"],
    ["field_values.1", undefined],
    ["reminders.1", "too far"],
    ["reminders", "too far"],
    ["title", undefined],
  ])("%s → %s", (path, expected) => {
    expect(errorAt(errors, path)).toBe(expected);
  });
});
