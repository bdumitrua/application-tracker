import type { Settings, SettingsInput } from "./types";

/** The form of the notification settings; an empty chat id is an empty string */
export type NotificationDraft = Pick<
  Settings,
  "timezone" | "all_day_reminder_time" | "default_reminders"
> & { telegram_chat_id: string };

export function draftFromSettings(settings: Settings): NotificationDraft {
  return {
    timezone: settings.timezone,
    all_day_reminder_time: settings.all_day_reminder_time.slice(0, 5),
    default_reminders: settings.default_reminders,
    telegram_chat_id: settings.telegram_chat_id ?? "",
  };
}

/** Null clears the chat id */
export function inputFromDraft(draft: NotificationDraft): SettingsInput {
  return { ...draft, telegram_chat_id: draft.telegram_chat_id.trim() || null };
}
