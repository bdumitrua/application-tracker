import { describe, expect, it } from "vitest";
import { settingsTabOf } from "./settingsTabs";

describe("settingsTabOf", () => {
  it.each([
    ["#notifications", "notifications"],
    ["#board", "board"],
    ["#statuses", "board"],
    ["#sources", "board"],
    ["#fields", "fields"],
    ["#company-fields", "fields"],
    ["#action-fields", "fields"],
    ["#import", "import"],
    ["#hh-import", "import"],
    ["fields", "fields"],
  ])("maps %s to %s", (hash, tab) => {
    expect(settingsTabOf(hash)).toBe(tab);
  });

  it("MAIL-28 opens the mailings category", () => {
    expect(settingsTabOf("#mailings")).toBe("mailings");
  });

  it.each(["", "#", "#unknown", "#constructor", "#__proto__"])(
    "falls back to notifications for %j",
    (hash) => {
      expect(settingsTabOf(hash)).toBe("notifications");
    },
  );
});
