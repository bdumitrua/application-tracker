import { formatDate, pluralize } from "./format";
import type { Recurrence } from "./types";

export const WEEKDAYS = [
  { day: 1, short: "пн" },
  { day: 2, short: "вт" },
  { day: 3, short: "ср" },
  { day: 4, short: "чт" },
  { day: 5, short: "пт" },
  { day: 6, short: "сб" },
  { day: 7, short: "вс" },
] as const;

/** 1 = Monday … 7 = Sunday of a "Y-m-d" date */
export function weekdayOf(iso: string): number {
  const [year = 0, month = 1, day = 1] = iso.split("-").map(Number);
  const jsDay = new Date(year, month - 1, day).getDay();
  return jsDay === 0 ? 7 : jsDay;
}

/** A weekly rule on the weekday of the action's date */
export function defaultRecurrence(date: string | null): Recurrence {
  return {
    frequency: "weekly",
    interval: 1,
    weekdays: date ? [weekdayOf(date)] : [1],
    ends: "never",
    until: null,
    count: null,
  };
}

function periodText(rule: Recurrence): string {
  const n = rule.interval;
  if (rule.frequency === "daily") {
    return n === 1
      ? "Каждый день"
      : `Каждые ${n} ${pluralize(n, "день", "дня", "дней")}`;
  }
  if (rule.frequency === "monthly") {
    return n === 1
      ? "Каждый месяц"
      : `Каждые ${n} ${pluralize(n, "месяц", "месяца", "месяцев")}`;
  }
  const days = WEEKDAYS.filter((w) => rule.weekdays.includes(w.day))
    .map((w) => w.short)
    .join(", ");
  const period =
    n === 1
      ? "Каждую неделю"
      : `Каждые ${n} ${pluralize(n, "неделю", "недели", "недель")}`;
  return days ? `${period}: ${days}` : period;
}

/** "Каждые 2 недели: пн, ср, до 30 нояб. 2026 г." */
export function recurrenceSummary(rule: Recurrence): string {
  const period = periodText(rule);
  if (rule.ends === "until" && rule.until) {
    return `${period}, до ${formatDate(rule.until)}`;
  }
  if (rule.ends === "count" && rule.count) {
    return `${period}, ${rule.count} ${pluralize(rule.count, "раз", "раза", "раз")}`;
  }
  return period;
}

/** Drops the fields that do not apply to the frequency or the end */
export function normalizeRecurrence(rule: Recurrence): Recurrence {
  return {
    frequency: rule.frequency,
    interval: Math.max(1, Math.floor(rule.interval) || 1),
    weekdays:
      rule.frequency === "weekly"
        ? [...rule.weekdays].sort((a, b) => a - b)
        : [],
    ends: rule.ends,
    until: rule.ends === "until" ? rule.until : null,
    count: rule.ends === "count" ? rule.count : null,
  };
}
