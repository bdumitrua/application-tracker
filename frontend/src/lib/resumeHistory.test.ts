import { describe, expect, it } from "vitest";
import {
  collapseDiff,
  lineDiff,
  versionChanges,
  versionLabel,
} from "./resumeHistory";
import type { ResumeVersion } from "./types";

describe("lineDiff", () => {
  it("marks added, removed and unchanged lines in order", () => {
    expect(lineDiff("a\nb\nc", "a\nc\nd")).toEqual([
      { kind: "same", text: "a" },
      { kind: "removed", text: "b" },
      { kind: "same", text: "c" },
      { kind: "added", text: "d" },
    ]);
  });

  it("shows a changed line as removed then added", () => {
    expect(lineDiff("PHP 7", "PHP 8")).toEqual([
      { kind: "removed", text: "PHP 7" },
      { kind: "added", text: "PHP 8" },
    ]);
  });

  it.each([
    [
      "no text before",
      null,
      "a\nb",
      [
        { kind: "added", text: "a" },
        { kind: "added", text: "b" },
      ],
    ],
    ["no text after", "a", null, [{ kind: "removed", text: "a" }]],
    ["no text at all", null, null, []],
  ])("%s", (_, before, after, expected) => {
    expect(lineDiff(before, after)).toEqual(expected);
  });
});

describe("collapseDiff", () => {
  const same = (text: string) => ({ kind: "same" as const, text });

  it("keeps two lines of context around a change and collapses the rest", () => {
    const lines = [
      same("1"),
      same("2"),
      same("3"),
      same("4"),
      { kind: "added" as const, text: "new" },
      same("5"),
      same("6"),
      same("7"),
      same("8"),
      same("9"),
    ];

    expect(collapseDiff(lines)).toEqual([
      { kind: "skipped", count: 2 },
      same("3"),
      same("4"),
      { kind: "added", text: "new" },
      same("5"),
      same("6"),
      { kind: "skipped", count: 3 },
    ]);
  });

  it("does not collapse a single line between two changes' contexts", () => {
    const lines = [
      { kind: "removed" as const, text: "x" },
      same("1"),
      same("2"),
      same("3"),
      same("4"),
      same("5"),
      { kind: "added" as const, text: "y" },
    ];

    expect(collapseDiff(lines)).toEqual(lines);
  });
});

describe("versionChanges", () => {
  const version = (overrides: Partial<ResumeVersion>): ResumeVersion => ({
    id: 1,
    number: 1,
    name: "Backend",
    url: null,
    text: null,
    note: null,
    files: [],
    created_at: "2026-11-18T12:00:00+00:00",
    ...overrides,
  });

  it("says the first version was created", () => {
    expect(versionChanges(undefined, version({}))).toEqual(["создано"]);
  });

  it("lists every changed part and the files added and removed", () => {
    const previous = version({
      files: [
        { id: 1, name: "old.pdf", size: 1 },
        { id: 2, name: "kept.pdf", size: 1 },
      ],
    });
    const next = version({
      name: "Backend PHP",
      url: "https://hh.ru/resume/1",
      text: "Text",
      files: [
        { id: 2, name: "kept.pdf", size: 1 },
        { id: 3, name: "new.pdf", size: 1 },
      ],
    });

    expect(versionChanges(previous, next)).toEqual([
      "название",
      "ссылка",
      "текст",
      "+ new.pdf",
      "− old.pdf",
    ]);
  });

  it("lists nothing when only the note differs", () => {
    expect(versionChanges(version({}), version({ note: "typo" }))).toEqual([]);
  });
});

describe("versionLabel", () => {
  it("shows the number and the date", () => {
    expect(versionLabel(3, "2026-11-12T10:00:00+00:00")).toBe(
      "v3 · 12 нояб. 2026 г.",
    );
  });
});
