import { describe, expect, it } from "vitest";
import {
  autoTitle,
  changeFieldsType,
  remindersForType,
  toActionInput,
  withDefaultFields,
} from "./actionDraft";
import type {
  ActionInput,
  ActionType,
  CustomField,
  Dictionaries,
  FieldValues,
  Settings,
} from "./types";

const draft = (patch: Partial<ActionInput>): ActionInput => ({
  type: "interview",
  title: "  Собеседование — Acme ",
  progress: "planned",
  application_id: 1,
  company_id: 2,
  date: "2026-11-20",
  time: "15:00",
  duration_minutes: 60,
  details: {},
  notes: "  ",
  contact_ids: [3],
  reminders: [],
  recurrence: null,
  field_values: {},
  ...patch,
});

describe("autoTitle", () => {
  it.each([
    ["interview", "Acme", "Собеседование — Acme"],
    ["reach_out", null, "Написать"],
    ["other", "Acme", "Acme"],
    ["other", null, ""],
  ] as const)("%s, %s → %s", (type, company, title) => {
    expect(autoTitle(type, company)).toBe(title);
  });
});

describe("toActionInput", () => {
  it("keeps only the details of the type and nulls blank texts", () => {
    const input = toActionInput(
      draft({
        details: { format: "online", location: " ", url: "x", purpose: "y" },
      }),
    );
    expect(input.title).toBe("Собеседование — Acme");
    expect(input.notes).toBeNull();
    expect(input.details).toEqual({
      format: "online",
      location: null,
      stage: null,
      outcome: null,
      rating: null,
    });
  });

  it("drops time, recurrence and duration where they do not apply", () => {
    const input = toActionInput(
      draft({
        type: "other",
        date: "",
        recurrence: {
          frequency: "daily",
          interval: 1,
          weekdays: [],
          ends: "never",
          until: null,
          count: null,
        },
      }),
    );
    expect(input).toMatchObject({
      date: null,
      time: null,
      duration_minutes: null,
      recurrence: null,
      details: {},
    });
  });

  it("clears contacts without a company and sends one reminder key", () => {
    const input = toActionInput(
      draft({
        company_id: null,
        reminders: [
          { id: 7, offset_minutes: 60, at: null },
          { offset_minutes: null, at: "2026-11-19 10:00" },
        ],
      }),
    );
    expect(input.contact_ids).toEqual([]);
    expect(input.reminders).toEqual([
      { id: 7, offset_minutes: 60, at: null },
      { offset_minutes: null, at: "2026-11-19 10:00" },
    ]);
  });
});

describe("withDefaultFields", () => {
  const field = (
    id: number,
    action_types: ActionType[],
    patch: Partial<CustomField> = {},
  ): CustomField => ({
    id,
    name: `Поле ${id}`,
    type: "string",
    scope: "action",
    action_types,
    is_default: true,
    position: id,
    values_count: 0,
    options: [],
    ...patch,
  });
  const dictionaries: Dictionaries = {
    statuses: [],
    sources: [],
    resumes: [],
    custom_fields: [
      field(1, ["interview"]),
      field(2, ["test_task"]),
      field(3, ["test_task"], { type: "checkbox" }),
      field(4, []),
      field(5, ["test_task"], { is_default: false }),
      field(6, [], { scope: "application" }),
    ],
  };

  it("ACT-15 attaches the default fields of the new type and keeps what is filled in", () => {
    expect(
      withDefaultFields({ 1: "a", 2: "b" }, dictionaries, "test_task"),
    ).toEqual({ 1: "a", 2: "b", 3: false, 4: null });
  });

  it("starts a new task with the fields of its type only", () => {
    expect(withDefaultFields({}, dictionaries, "interview")).toEqual({
      1: null,
      4: null,
    });
  });

  it("ACT-15 a type changed and changed back leaves no empty fields of the other one", () => {
    const opened = { 1: null, 4: null };
    const other = changeFieldsType(opened, dictionaries, {
      from: "interview",
      to: "test_task",
      kept: Object.keys(opened),
    });
    expect(other).toEqual({ 1: null, 2: null, 3: false, 4: null });
    expect(
      changeFieldsType(other, dictionaries, {
        from: "test_task",
        to: "interview",
        kept: Object.keys(opened),
      }),
    ).toEqual(opened);
  });

  it.each<[string, FieldValues, string[], FieldValues]>([
    ["a filled one stays", { 2: "b", 3: true }, [], { 2: "b", 3: true }],
    ["a blank one goes", { 2: "  ", 3: false }, [], {}],
    [
      "one of the record or attached by hand stays",
      { 2: null },
      ["2"],
      { 2: null },
    ],
    ["one that is no default stays", { 5: null }, [], { 5: null }],
  ])("ACT-15 a field of the old type: %s", (_, values, kept, left) => {
    expect(
      changeFieldsType(values, dictionaries, {
        from: "test_task",
        to: "interview",
        kept,
      }),
    ).toEqual({ ...left, 1: null, 4: null });
  });
});

describe("remindersForType", () => {
  const settings: Settings = {
    timezone: null,
    all_day_reminder_time: "10:00",
    default_reminders: {
      interview: [1440, 60],
      test_task: [1440],
      reach_out: [],
      follow_up: [],
      other: [],
    },
    telegram_configured: false,
    telegram_chat_id: null,
    mailing_jitter_minutes: 15,
    mailing_pause_min_seconds: 30,
    mailing_pause_max_seconds: 120,
    mailing_daily_limit: 20,
    mailing_error_threshold: 3,
  };
  const offsets = (minutes: number[]) =>
    minutes.map((offset_minutes) => ({ offset_minutes, at: null }));

  it.each([
    ["untouched defaults → the new type's", [1440, 60], [1440]],
    ["edited offsets stay", [120], [120]],
    ["removed all stay empty", [], []],
  ])("%s", (_, current, expected) => {
    const result = remindersForType(
      offsets(current),
      settings,
      "interview",
      "test_task",
    );
    expect(result.map((r) => r.offset_minutes)).toEqual(expected);
  });

  it("keeps an exact-time reminder", () => {
    const current = [{ offset_minutes: null, at: "2026-11-19 09:00" }];
    expect(
      remindersForType(current, settings, "test_task", "interview"),
    ).toEqual(current);
  });
});
