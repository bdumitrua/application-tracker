export type ActionsView = "board" | "calendar" | "split";

/** The board and the calendar side by side need a desktop-wide screen */
export function actionsView(
  stored: string | undefined,
  isWide: boolean,
): ActionsView {
  if (stored === "calendar") return "calendar";
  if (stored === "split" && isWide) return "split";
  return "board";
}

/** Calendar width in the split view, in percent of the screen */
export const CALENDAR_WIDTH = { min: 25, max: 65, initial: 40, step: 5 };

export function clampCalendarWidth(value: number): number {
  return Math.min(
    CALENDAR_WIDTH.max,
    Math.max(CALENDAR_WIDTH.min, Math.round(value)),
  );
}

/** The calendar sits on the right: it spans from the pointer to the right edge */
export function calendarWidthAt(
  pointerX: number,
  area: { left: number; width: number },
): number {
  return clampCalendarWidth(
    ((area.left + area.width - pointerX) / area.width) * 100,
  );
}

export function parseCalendarWidth(stored: string | undefined): number {
  const value = Number(stored);
  return stored && Number.isFinite(value)
    ? clampCalendarWidth(value)
    : CALENDAR_WIDTH.initial;
}
