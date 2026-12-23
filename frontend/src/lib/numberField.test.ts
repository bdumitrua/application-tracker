import { describe, expect, it } from "vitest";
import { shownNumber } from "./numberField";

describe("shownNumber", () => {
  it.each([
    ["1.0 on the way to 1.05", "1.0", 1, "1.0"],
    ["a cleared field that must keep a number", "", 1, ""],
    ["a leading zero", "05", 5, "05"],
  ])("while typing keeps the text: %s", (_, text, value, expected) => {
    expect(shownNumber(text, value)).toBe(expected);
  });

  it.each([
    [1.05, "1.05"],
    [0, "0"],
    [null, ""],
  ])("at rest shows the stored %s", (value, expected) => {
    expect(shownNumber(null, value)).toBe(expected);
  });
});
