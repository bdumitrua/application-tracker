import { describe, expect, it } from "vitest";
import { parseRecordId } from "./recordId";

describe("parseRecordId", () => {
  it("reads a positive integer", () => {
    expect(parseRecordId("42")).toBe(42);
  });

  it.each([undefined, "", "0", "-1", "1.5", "abc", "5abc"])(
    "rejects %j",
    (value) => {
      expect(parseRecordId(value)).toBeNull();
    },
  );
});
