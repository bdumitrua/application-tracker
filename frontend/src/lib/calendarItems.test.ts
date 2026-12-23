import { describe, expect, it } from "vitest";
import { addMinutes, toCalendarItems } from "./calendarItems";
import type { Action, ActionCalendar } from "./types";

const action = (patch: Partial<Action>): Action => ({
  id: 1,
  type: "interview",
  title: "Собеседование — Acme",
  progress: "planned",
  date: "2026-11-20",
  time: "15:00:00",
  duration_minutes: 90,
  details: {},
  notes: null,
  recurrence: null,
  application: null,
  company: { id: 9, name: "Acme" },
  contact_ids: [],
  reminders: [],
  field_values: {},
  files: [],
  completed_at: null,
  created_at: "2026-11-18T10:00:00Z",
  updated_at: "2026-11-18T10:00:00Z",
  ...patch,
});

describe("addMinutes", () => {
  it.each([
    ["2026-11-20", "15:00", 90, "2026-11-20T16:30:00"],
    ["2026-11-20", "23:45", 30, "2026-11-21T00:15:00"],
  ])("%s %s + %i → %s", (date, time, minutes, expected) => {
    expect(addMinutes(date, time, minutes)).toBe(expected);
  });
});

describe("toCalendarItems", () => {
  const calendar: ActionCalendar = {
    actions: [
      action({}),
      action({
        id: 2,
        type: "other",
        time: null,
        progress: "done",
        company: null,
      }),
      action({ id: 3, type: "follow_up", date: null }),
    ],
    projected: [
      {
        action_id: 1,
        date: "2026-11-27",
        time: "15:00",
        duration_minutes: 90,
        type: "interview",
        title: "Собеседование — Acme",
        company_id: 9,
      },
    ],
  };

  it("maps timed, all-day, and projected entries and skips undated ones", () => {
    const items = toCalendarItems(calendar, { types: [], companyIds: [] });
    expect(
      items.map(({ id, actionId, start, end, allDay, classNames }) => ({
        id,
        actionId,
        start,
        end,
        allDay,
        classNames,
      })),
    ).toEqual([
      {
        id: "a1",
        actionId: 1,
        start: "2026-11-20T15:00:00",
        end: "2026-11-20T16:30:00",
        allDay: false,
        classNames: [],
      },
      {
        id: "a2",
        actionId: 2,
        start: "2026-11-20",
        end: undefined,
        allDay: true,
        classNames: ["is-done"],
      },
      {
        id: "p1-2026-11-27",
        actionId: 1,
        start: "2026-11-27T15:00:00",
        end: "2026-11-27T16:30:00",
        allDay: false,
        classNames: ["is-projected"],
      },
    ]);
  });

  it("filters projected repeats by the company of their source", () => {
    const items = toCalendarItems(calendar, { types: [], companyIds: [9] });
    expect(items.map((item) => item.id)).toEqual(["a1", "p1-2026-11-27"]);
  });

  it("keeps a repeat of the company when its source is outside the range", () => {
    const items = toCalendarItems(
      { actions: [], projected: calendar.projected },
      { types: [], companyIds: [9] },
    );
    expect(items.map((item) => item.id)).toEqual(["p1-2026-11-27"]);
  });
});
