import { useState } from "react";
import {
  draftFromSettings,
  inputFromDraft,
  type NotificationDraft,
} from "@/lib/notificationDraft";
import type { ActionType, Settings } from "@/lib/types";

/** Edit state of the notification settings; `settings` is read once (remount to reset) */
export function useSettingsDraft(settings: Settings) {
  const [draft, setDraft] = useState(() => draftFromSettings(settings));
  const [saved, setSaved] = useState(() => JSON.stringify(draft));

  const set = <K extends keyof NotificationDraft>(
    key: K,
    value: NotificationDraft[K],
  ) => setDraft((current) => ({ ...current, [key]: value }));

  const setDefaults = (type: ActionType, offsets: number[]) =>
    setDraft((current) => ({
      ...current,
      default_reminders: { ...current.default_reminders, [type]: offsets },
    }));

  return {
    draft,
    input: inputFromDraft(draft),
    isDirty: JSON.stringify(draft) !== saved,
    set,
    setDefaults,
    markSaved: () => setSaved(JSON.stringify(draft)),
  };
}
