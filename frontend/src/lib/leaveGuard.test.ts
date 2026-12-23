import { describe, expect, it } from "vitest";
import { AFTER_SAVE, mustAskToLeave, type Leaving } from "./leaveGuard";

const place = (pathname: string, search = "", state: unknown = null) => ({
  pathname,
  search,
  state,
});

const leaving = (patch: Partial<Leaving>): Leaving => ({
  currentLocation: place("/resumes/1"),
  nextLocation: place("/board"),
  historyAction: "PUSH",
  ...patch,
});

describe("mustAskToLeave", () => {
  it.each<[string, Partial<Leaving>]>([
    ["another page", {}],
    ["the Back button", { historyAction: "POP" }],
    [
      "another view of the same page",
      { nextLocation: place("/resumes/1", "?version=2") },
    ],
    [
      "Back to a page once opened after a save",
      {
        nextLocation: place("/board", "", AFTER_SAVE.state),
        historyAction: "POP",
      },
    ],
  ])("asks before %s when something is unsaved", (_, patch) => {
    expect(mustAskToLeave(true, leaving(patch))).toBe(true);
  });

  it.each<[string, boolean, Partial<Leaving>]>([
    ["nothing is unsaved", false, {}],
    ["the page stays the same", true, { nextLocation: place("/resumes/1") }],
    [
      "the app itself leaves after a save or a delete",
      true,
      { nextLocation: place("/board", "", AFTER_SAVE.state) },
    ],
  ])("lets go when %s", (_, isDirty, patch) => {
    expect(mustAskToLeave(isDirty, leaving(patch))).toBe(false);
  });
});
