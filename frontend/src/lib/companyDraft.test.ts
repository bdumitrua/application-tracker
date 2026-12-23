import { describe, expect, it } from "vitest";
import { contactErrorPath } from "./companyDraft";

describe("contactErrorPath", () => {
  // the empty first row is not sent, so the server counts from the second
  const contacts = [
    { key: "new-1", name: " ", value: "" },
    { key: "new-2", name: "", value: "t.me/anna" },
    { id: 8, key: "id-8", name: "Boris", value: null },
  ];
  it.each([
    ["contacts.0.name", "contacts.new-2.name"],
    ["contacts.1.id", "contacts.id-8.id"],
    ["contacts.5.name", "contacts.5.name"],
    ["contacts", "contacts"],
    ["name", "name"],
  ])("%s → %s", (path, expected) => {
    expect(contactErrorPath(path, contacts)).toBe(expected);
  });
});
