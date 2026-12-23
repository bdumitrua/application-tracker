import { describe, expect, it } from "vitest";
import { fileRejection, fileSizeLabel } from "./actionFiles";

const MB = 1024 * 1024;

describe("fileSizeLabel", () => {
  it.each([
    [500, "500 Б"],
    [1024, "1 КБ"],
    [1536, "1,5 КБ"],
    [120 * 1024, "120 КБ"],
    [20 * MB, "20 МБ"],
    [2.25 * MB, "2,3 МБ"],
  ])("%i", (bytes, expected) => {
    expect(fileSizeLabel(bytes)).toBe(expected);
  });
});

describe("fileRejection", () => {
  it.each([
    ["exactly 20 MB with 4 attached", 20 * MB, 4, null],
    ["over 20 MB", 20 * MB + 1, 0, "Файл больше 20 МБ."],
    ["a sixth file", 1, 5, "Можно прикрепить не больше 5 файлов."],
  ])("%s", (_, size, attached, expected) => {
    expect(fileRejection(size, attached)).toBe(expected);
  });

  it("MAIL-3 takes up to 10 files of a mailing", () => {
    expect(fileRejection(1, 9, 10)).toBeNull();
    expect(fileRejection(1, 10, 10)).toBe(
      "Можно прикрепить не больше 10 файлов.",
    );
  });
});
