// Due-date logic of actions: board columns and short "when" texts, by the device's local date

export const BOARD_COLUMNS = [
  { key: "overdue", title: "Просрочено" },
  { key: "today", title: "Сегодня" },
  { key: "tomorrow", title: "Завтра" },
  { key: "week", title: "Ближайшие 7 дней" },
  { key: "later", title: "Позже" },
  { key: "none", title: "Без срока" },
] as const;

export type BoardColumnKey = (typeof BOARD_COLUMNS)[number]["key"];

type Dated = { id: number; date: string | null; time: string | null };

const pad = (n: number) => String(n).padStart(2, "0");

/** "2026-11-18" of a local date */
export function isoDate(date: Date): string {
  return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())}`;
}

/** "15:04" of a local time */
export function isoTime(date: Date): string {
  return `${pad(date.getHours())}:${pad(date.getMinutes())}`;
}

/** Calendar arithmetic on "Y-m-d" strings, immune to DST shifts */
export function addDays(iso: string, days: number): string {
  const [year = 0, month = 1, day = 1] = iso.split("-").map(Number);
  return isoDate(new Date(year, month - 1, day + days));
}

export function columnOf(action: Omit<Dated, "id">, now: Date): BoardColumnKey {
  if (action.date === null) return "none";
  const today = isoDate(now);
  if (action.date < today) return "overdue";
  if (action.date === today) {
    return action.time !== null && action.time.slice(0, 5) < isoTime(now)
      ? "overdue"
      : "today";
  }
  if (action.date === addDays(today, 1)) return "tomorrow";
  if (action.date <= addDays(today, 7)) return "week";
  return "later";
}

/** Date, then all-day before timed, then time, then id */
function compareDue(a: Dated, b: Dated): number {
  const byDate = (a.date ?? "").localeCompare(b.date ?? "");
  if (byDate !== 0) return byDate;
  if ((a.time === null) !== (b.time === null)) return a.time === null ? -1 : 1;
  const byTime = (a.time ?? "").localeCompare(b.time ?? "");
  return byTime !== 0 ? byTime : a.id - b.id;
}

export function groupByColumn<T extends Dated>(
  actions: T[],
  now: Date,
): Record<BoardColumnKey, T[]> {
  const groups: Record<BoardColumnKey, T[]> = {
    overdue: [],
    today: [],
    tomorrow: [],
    week: [],
    later: [],
    none: [],
  };
  for (const action of [...actions].sort(compareDue)) {
    groups[columnOf(action, now)].push(action);
  }
  return groups;
}

const shortDate = new Intl.DateTimeFormat("ru-RU", {
  day: "numeric",
  month: "short",
});
const shortDateWithYear = new Intl.DateTimeFormat("ru-RU", {
  day: "numeric",
  month: "short",
  year: "numeric",
});

/** "сегодня 15:00", "завтра", "28 нояб. 10:30", "3 янв. 2027 г.", or null */
export function formatWhen(
  date: string | null,
  time: string | null,
  now: Date,
): string | null {
  if (date === null) return null;
  const today = isoDate(now);
  const [year = 0, month = 1, day = 1] = date.split("-").map(Number);
  let text: string;
  if (date === today) text = "сегодня";
  else if (date === addDays(today, 1)) text = "завтра";
  else if (date === addDays(today, -1)) text = "вчера";
  else {
    const local = new Date(year, month - 1, day);
    text = (year === now.getFullYear() ? shortDate : shortDateWithYear).format(
      local,
    );
  }
  return time ? `${text} ${time.slice(0, 5)}` : text;
}

export type ActionFilters = { types: string[]; companyIds: number[] };

export const NO_ACTION_FILTERS: ActionFilters = { types: [], companyIds: [] };

/** An empty list means "any" */
export function matchesFilters(
  action: { type: string; companyId: number | null },
  filters: ActionFilters,
): boolean {
  if (filters.types.length > 0 && !filters.types.includes(action.type)) {
    return false;
  }
  return (
    filters.companyIds.length === 0 ||
    (action.companyId !== null && filters.companyIds.includes(action.companyId))
  );
}

type WithProgress = Dated & { progress: string; updated_at: string };

const isOpen = (action: WithProgress) =>
  action.progress === "planned" || action.progress === "in_progress";

/** For a record page: open ones by due date (undated last), then closed ones, last changed first */
export function sortForRecord<T extends WithProgress>(actions: T[]): T[] {
  const open = actions
    .filter(isOpen)
    .sort((a, b) =>
      a.date === null || b.date === null
        ? Number(a.date === null) - Number(b.date === null)
        : compareDue(a, b),
    );
  const closed = actions
    .filter((a) => !isOpen(a))
    .sort((a, b) => b.updated_at.localeCompare(a.updated_at));
  return [...open, ...closed];
}
