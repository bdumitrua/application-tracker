import { matchesFilters, type ActionFilters } from "./actionBoard";
import type { ActionCalendar, ActionProgress, ActionType } from "./types";

/** What FullCalendar needs of one entry; a subset of its EventInput */
export type CalendarItem = {
  id: string;
  /** the action an entry opens: projected repeats open their source */
  actionId: number;
  title: string;
  start: string;
  end?: string;
  allDay: boolean;
  backgroundColor: string;
  borderColor: string;
  textColor: string;
  classNames: string[];
};

const TYPE_COLOR: Record<ActionType, string> = {
  interview: "--color-status-violet",
  test_task: "--color-status-amber",
  reach_out: "--color-status-blue",
  follow_up: "--color-status-cyan",
  other: "--color-status-slate",
};

/** Timed actions without a duration take half an hour on the grid */
const DEFAULT_MINUTES = 30;

const pad = (n: number) => String(n).padStart(2, "0");

/** "2026-11-20T15:00:00" plus minutes, as local wall-clock */
export function addMinutes(
  date: string,
  time: string,
  minutes: number,
): string {
  const [year = 0, month = 1, day = 1] = date.split("-").map(Number);
  const [hour = 0, minute = 0] = time.split(":").map(Number);
  const end = new Date(year, month - 1, day, hour, minute + minutes);
  return `${end.getFullYear()}-${pad(end.getMonth() + 1)}-${pad(end.getDate())}T${pad(end.getHours())}:${pad(end.getMinutes())}:00`;
}

type Entry = {
  key: string;
  actionId: number;
  type: ActionType;
  title: string;
  date: string;
  time: string | null;
  duration: number | null;
  progress: ActionProgress | "projected";
};

function toItem(entry: Entry): CalendarItem {
  const color = `var(${TYPE_COLOR[entry.type]})`;
  const time = entry.time?.slice(0, 5) ?? null;
  const classNames =
    entry.progress === "projected"
      ? ["is-projected"]
      : entry.progress === "done"
        ? ["is-done"]
        : entry.progress === "cancelled"
          ? ["is-cancelled"]
          : [];
  return {
    id: entry.key,
    actionId: entry.actionId,
    title: entry.title,
    start: time ? `${entry.date}T${time}:00` : entry.date,
    end: time
      ? addMinutes(entry.date, time, entry.duration ?? DEFAULT_MINUTES)
      : undefined,
    allDay: time === null,
    backgroundColor: `color-mix(in oklab, ${color} 22%, transparent)`,
    borderColor: `color-mix(in oklab, ${color} 60%, transparent)`,
    textColor: "var(--color-fg)",
    classNames,
  };
}

/** Actions and their projected repeats, filtered like the board */
export function toCalendarItems(
  calendar: ActionCalendar,
  filters: ActionFilters,
): CalendarItem[] {
  const items: CalendarItem[] = [];
  for (const action of calendar.actions) {
    if (action.date === null) continue;
    const companyId = action.company?.id ?? null;
    if (!matchesFilters({ type: action.type, companyId }, filters)) continue;
    items.push(
      toItem({
        key: `a${action.id}`,
        actionId: action.id,
        type: action.type,
        title: action.title,
        date: action.date,
        time: action.time,
        duration: action.duration_minutes,
        progress: action.progress,
      }),
    );
  }
  for (const repeat of calendar.projected) {
    const source = { type: repeat.type, companyId: repeat.company_id };
    if (!matchesFilters(source, filters)) continue;
    items.push(
      toItem({
        key: `p${repeat.action_id}-${repeat.date}`,
        actionId: repeat.action_id,
        type: repeat.type,
        title: repeat.title,
        date: repeat.date,
        time: repeat.time,
        duration: repeat.duration_minutes,
        progress: "projected",
      }),
    );
  }
  return items;
}
