import { describe, expect, it } from "vitest";
import { loginPath, safeNext } from "./auth";

describe("loginPath", () => {
  it("AUTH-13 keeps the hh import data in the hash", () => {
    expect(
      loginPath({ pathname: "/import/hh", search: "", hash: '#{"a":1}' }),
    ).toBe("/login?next=%2Fimport%2Fhh%23%7B%22a%22%3A1%7D");
  });

  it("AUTH-1 keeps the path and the query", () => {
    expect(
      loginPath({ pathname: "/table", search: "?stage[]=2", hash: "" }),
    ).toBe("/login?next=%2Ftable%3Fstage%5B%5D%3D2");
  });

  it("does not point back to the login page", () => {
    expect(
      loginPath({ pathname: "/login", search: "?next=%2Fboard", hash: "" }),
    ).toBe("/login");
  });
});

describe("safeNext", () => {
  const ORIGIN = "http://tracker.test:8080";

  it.each([
    ["/import/hh#{}", "/import/hh#{}"],
    [
      "/import/hh#%7B%22a%22%3A%22%D0%B1%22%7D",
      "/import/hh#%7B%22a%22%3A%22%D0%B1%22%7D",
    ],
    ["/actions/5?tab=files", "/actions/5?tab=files"],
  ])("AUTH-13 returns to %s", (next, expected) => {
    expect(safeNext(next, ORIGIN)).toBe(expected);
  });

  it.each([
    null,
    "",
    "https://evil.example",
    "//evil.example",
    "/\\evil.example",
    // browsers drop tabs and line breaks from an address before they read it
    "/\t/evil.example",
    "/\n/evil.example",
    "/\r/evil.example",
    "/\t\\evil.example",
    "\t//evil.example",
    "/\t/evil.example/import/hh#{}",
    "http://tracker.test:8080/table",
    "http://[",
    "javascript:alert(1)",
    "board",
    "/login",
    "/login?next=%2Fboard",
    "/./login",
  ])("AUTH-13 falls back to the board for %j", (next) => {
    expect(safeNext(next, ORIGIN)).toBe("/board");
  });
});
