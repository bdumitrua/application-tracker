import { expect, it } from "vitest";
import { draftFromSettings, inputFromDraft } from "./notificationDraft";
import type { Settings } from "./types";

const settings: Settings = {
  timezone: "Europe/Chisinau",
  all_day_reminder_time: "10:00:00",
  default_reminders: {
    interview: [60],
    test_task: [],
    reach_out: [],
    follow_up: [],
    other: [],
  },
  telegram_configured: true,
  telegram_chat_id: null,
  mailing_jitter_minutes: 15,
  mailing_pause_min_seconds: 30,
  mailing_pause_max_seconds: 120,
  mailing_daily_limit: 20,
  mailing_error_threshold: 3,
};

it("edits only the notification settings", () => {
  expect(draftFromSettings(settings)).toEqual({
    timezone: "Europe/Chisinau",
    all_day_reminder_time: "10:00",
    default_reminders: settings.default_reminders,
    telegram_chat_id: "",
  });
});

it.each([
  ["-1001234567890", "-1001234567890"],
  [" 123456 ", "123456"],
  ["", null],
  ["   ", null],
])("AUTH-15 sends the chat id %j as %j", (typed, sent) => {
  const draft = { ...draftFromSettings(settings), telegram_chat_id: typed };
  expect(inputFromDraft(draft).telegram_chat_id).toBe(sent);
});
