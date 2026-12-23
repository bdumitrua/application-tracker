import type { ReminderInput } from "./types";

export const OFFSET_UNITS = ["minutes", "hours", "days"] as const;
export type OffsetUnit = (typeof OFFSET_UNITS)[number];

export const UNIT_MINUTES: Record<OffsetUnit, number> = {
  minutes: 1,
  hours: 60,
  days: 1440,
};

export const UNIT_LABELS: Record<OffsetUnit, string> = {
  minutes: "мин",
  hours: "ч",
  days: "дн",
};

export const MAX_REMINDERS = 5;

/** 120 → 2 hours; the largest unit that divides the offset evenly */
export function splitOffset(minutes: number): {
  amount: number;
  unit: OffsetUnit;
} {
  if (minutes > 0 && minutes % 1440 === 0) {
    return { amount: minutes / 1440, unit: "days" };
  }
  if (minutes > 0 && minutes % 60 === 0) {
    return { amount: minutes / 60, unit: "hours" };
  }
  return { amount: minutes, unit: "minutes" };
}

/** The unit the user picked lasts for the value it was picked with: 0 days stay days */
export function offsetUnit(
  picked: { minutes: number; unit: OffsetUnit },
  minutes: number,
): OffsetUnit {
  return picked.minutes === minutes ? picked.unit : splitOffset(minutes).unit;
}

/** 2880 minutes in days → 2; at most two decimals */
export function offsetAmount(minutes: number, unit: OffsetUnit): number {
  return Math.round((minutes / UNIT_MINUTES[unit]) * 100) / 100;
}

/** 2 days → 2880; whole minutes, never negative */
export function offsetMinutes(amount: number, unit: OffsetUnit): number {
  return Math.max(0, Math.round(amount * UNIT_MINUTES[unit]));
}

/** The date and the time of an exact reminder; either is "" while it is cleared */
export function splitMoment(at: string): { date: string; time: string } {
  const [date = "", time = ""] = at.split(" ");
  return { date, time: time.slice(0, 5) };
}

export function joinMoment({
  date,
  time,
}: {
  date: string;
  time: string;
}): string {
  return `${date} ${time}`;
}

/** A form reminder and a saved one fire by the same rule */
export function isSameReminder(
  row: ReminderInput,
  saved: ReminderInput,
): boolean {
  const a = toReminderPayload(row);
  const b = toReminderPayload(saved);
  return a.offset_minutes === b.offset_minutes && a.at === b.at;
}

/** Exactly one of the two keys is non-null, as the API expects */
export function toReminderPayload(reminder: ReminderInput): ReminderInput {
  const id = reminder.id === undefined ? {} : { id: reminder.id };
  return reminder.at !== null
    ? { ...id, offset_minutes: null, at: reminder.at }
    : { ...id, offset_minutes: reminder.offset_minutes, at: null };
}
