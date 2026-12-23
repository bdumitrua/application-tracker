import { expect, it } from "vitest";
import { nameToSave } from "./inlineName";

it("saves the trimmed new name", () => {
  expect(nameToSave("  Оффер ", "Отказ", false)).toBe("Оффер");
});

it("saves nothing after Escape", () => {
  expect(nameToSave("Оффер", "Отказ", true)).toBeNull();
});

it.each(["", "   ", "Отказ", " Отказ "])("saves nothing for %j", (text) => {
  expect(nameToSave(text, "Отказ", false)).toBeNull();
});
