import { describe, expect, it } from "vitest";
import { adoptSavedIds } from "./savedIds";

type Row = { id?: number; key?: string; name: string };

const same = (a: Row, b: Row) => a.name.trim() === b.name.trim();

describe("adoptSavedIds", () => {
  it("gives a new row the id of the saved row with the same content", () => {
    const draft: Row[] = [
      { id: 1, name: "Анна" },
      { key: "new-1", name: "Борис" },
    ];
    const saved: Row[] = [
      { id: 1, name: "Анна" },
      { id: 7, name: "Борис" },
    ];

    expect(adoptSavedIds(draft, saved, same)).toEqual([
      { id: 1, name: "Анна" },
      { id: 7, key: "new-1", name: "Борис" },
    ]);
  });

  it("matches untrimmed draft text through the comparison", () => {
    const draft: Row[] = [{ key: "a", name: " Борис " }];
    const saved: Row[] = [{ id: 7, name: "Борис" }];

    expect(adoptSavedIds(draft, saved, same)).toEqual([
      { id: 7, key: "a", name: " Борис " },
    ]);
  });

  it("gives two equal new rows different ids", () => {
    const draft: Row[] = [
      { key: "a", name: "HR" },
      { key: "b", name: "HR" },
    ];
    const saved: Row[] = [
      { id: 3, name: "HR" },
      { id: 4, name: "HR" },
    ];

    expect(adoptSavedIds(draft, saved, same)).toEqual([
      { id: 3, key: "a", name: "HR" },
      { id: 4, key: "b", name: "HR" },
    ]);
  });

  it("leaves a row edited while saving without an id", () => {
    const draft: Row[] = [{ key: "a", name: "Борис Иванов" }];
    const saved: Row[] = [{ id: 7, name: "Борис" }];

    expect(adoptSavedIds(draft, saved, same)).toEqual([
      { key: "a", name: "Борис Иванов" },
    ]);
  });

  it("never reuses an id the draft already holds", () => {
    const draft: Row[] = [
      { id: 1, name: "HR" },
      { key: "a", name: "HR" },
    ];
    const saved: Row[] = [
      { id: 1, name: "HR" },
      { id: 2, name: "HR" },
    ];

    expect(adoptSavedIds(draft, saved, same)).toEqual([
      { id: 1, name: "HR" },
      { id: 2, key: "a", name: "HR" },
    ]);
  });

  it("returns an empty list unchanged", () => {
    expect(adoptSavedIds([], [{ id: 1, name: "HR" }], same)).toEqual([]);
  });
});
