import {
  blankToNull,
  emptyValue,
  normalizeFieldValues,
} from "./applicationDraft";
import { ACTION_TITLE_PREFIX } from "./labels";
import { normalizeRecurrence } from "./recurrence";
import { toReminderPayload } from "./reminders";
import type {
  Action,
  ActionDetails,
  ActionInput,
  ActionType,
  CustomField,
  Dictionaries,
  FieldValues,
  ReminderInput,
  Settings,
} from "./types";

/** The `details` keys each type carries; the rest are dropped on save */
export const DETAIL_KEYS: Record<ActionType, (keyof ActionDetails)[]> = {
  interview: ["format", "location", "stage", "outcome", "rating"],
  test_task: ["issued_on", "task_url", "task_text", "submit_to"],
  reach_out: ["purpose", "channel"],
  follow_up: ["url"],
  other: [],
};

export const DEFAULT_INTERVIEW_MINUTES = 60;

export type NewActionParams = {
  type: ActionType;
  applicationId: number | null;
  companyId: number | null;
  /** the company name for the prefilled title */
  companyName: string | null;
  date: string | null;
  time: string | null;
};

/** "Интервью — Acme"; the type alone or the company alone when one is missing */
export function autoTitle(
  type: ActionType,
  companyName: string | null,
): string {
  const prefix = ACTION_TITLE_PREFIX[type];
  if (prefix && companyName) return `${prefix} — ${companyName}`;
  return prefix || companyName || "";
}

/** Custom fields of scope "action" that apply to the type */
export function actionFields(
  dictionaries: Dictionaries,
  type: ActionType,
): CustomField[] {
  return dictionaries.custom_fields.filter(
    (field) =>
      field.scope === "action" &&
      (field.action_types.length === 0 || field.action_types.includes(type)),
  );
}

function emptyDefaultFields(
  dictionaries: Dictionaries,
  type: ActionType,
): FieldValues {
  return Object.fromEntries(
    actionFields(dictionaries, type)
      .filter((field) => field.is_default)
      .map((field) => [field.id, emptyValue(field.type)]),
  );
}

/** The default fields of the type join the values a task already has */
export function withDefaultFields(
  values: FieldValues,
  dictionaries: Dictionaries,
  type: ActionType,
): FieldValues {
  return { ...emptyDefaultFields(dictionaries, type), ...values };
}

/**
 * ACT-15: the default fields of the new type join, the ones the old type
 * brought leave while they are empty. `kept` are the ids that stay even then:
 * the fields of the saved task and the ones the user attached.
 */
export function changeFieldsType(
  values: FieldValues,
  dictionaries: Dictionaries,
  { from, to, kept }: { from: ActionType; to: ActionType; kept: string[] },
): FieldValues {
  const brought = emptyDefaultFields(dictionaries, from);
  const left = Object.entries(normalizeFieldValues(values))
    .filter(
      ([id, value]) =>
        id in brought &&
        !kept.includes(id) &&
        JSON.stringify(value) === JSON.stringify(brought[id]),
    )
    .map(([id]) => id);
  const staying = Object.entries(values).filter(([id]) => !left.includes(id));
  return withDefaultFields(Object.fromEntries(staying), dictionaries, to);
}

export function defaultReminders(
  settings: Settings,
  type: ActionType,
): ReminderInput[] {
  return (settings.default_reminders[type] ?? []).map((offset, index) => ({
    key: `default-${type}-${index}`,
    offset_minutes: offset,
    at: null,
  }));
}

/**
 * Reminders after the type changes: the new type's defaults while the user
 * has not touched the old type's ones, otherwise the user's own list.
 */
export function remindersForType(
  current: ReminderInput[],
  settings: Settings,
  from: ActionType,
  to: ActionType,
): ReminderInput[] {
  const defaults = settings.default_reminders[from] ?? [];
  const isUntouched =
    current.length === defaults.length &&
    current.every(
      (reminder, index) =>
        reminder.at === null && reminder.offset_minutes === defaults[index],
    );
  return isUntouched ? defaultReminders(settings, to) : current;
}

export function newActionDraft(
  params: NewActionParams,
  dictionaries: Dictionaries,
  settings: Settings,
): ActionInput {
  const isInterview = params.type === "interview";
  return {
    type: params.type,
    title: autoTitle(params.type, params.companyName),
    progress: "planned",
    application_id: params.applicationId,
    company_id: params.companyId,
    date: params.date,
    time: params.time,
    duration_minutes: isInterview ? DEFAULT_INTERVIEW_MINUTES : null,
    details: {},
    notes: null,
    contact_ids: [],
    reminders: defaultReminders(settings, params.type),
    recurrence: null,
    field_values: withDefaultFields({}, dictionaries, params.type),
  };
}

export function draftFromAction(action: Action): ActionInput {
  return {
    type: action.type,
    title: action.title,
    progress: action.progress,
    application_id: action.application?.id ?? null,
    company_id: action.company?.id ?? null,
    date: action.date,
    time: action.time ? action.time.slice(0, 5) : null,
    duration_minutes: action.duration_minutes,
    details: action.details,
    notes: action.notes,
    contact_ids: action.contact_ids,
    reminders: action.reminders.map((r) => ({
      id: r.id,
      offset_minutes: r.offset_minutes,
      at: r.at,
    })),
    recurrence: action.recurrence,
    field_values: action.field_values,
  };
}

function pickDetails(type: ActionType, details: ActionDetails): ActionDetails {
  const picked: Record<string, string | number | null> = {};
  for (const key of DETAIL_KEYS[type]) {
    const value = details[key] ?? null;
    picked[key] = typeof value === "string" ? blankToNull(value) : value;
  }
  return picked;
}

/** The request body: only the type's details, no time without a date, trimmed texts */
export function toActionInput(draft: ActionInput): ActionInput {
  const date = blankToNull(draft.date);
  return {
    ...draft,
    title: draft.title.trim(),
    date,
    time: date === null ? null : blankToNull(draft.time),
    duration_minutes:
      draft.type === "interview" ? draft.duration_minutes : null,
    details: pickDetails(draft.type, draft.details),
    notes: blankToNull(draft.notes),
    contact_ids: draft.company_id === null ? [] : draft.contact_ids,
    reminders: draft.reminders.map(toReminderPayload),
    recurrence:
      draft.recurrence && date !== null
        ? normalizeRecurrence(draft.recurrence)
        : null,
    field_values: normalizeFieldValues(draft.field_values),
  };
}
