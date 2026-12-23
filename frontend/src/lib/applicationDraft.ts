import type {
  Application,
  ApplicationInput,
  CustomField,
  Dictionaries,
  FieldScope,
  FieldValue,
  FieldValues,
} from "./types";

/** Catalog fields of one kind of record, in catalog order */
export function fieldsOf(
  dictionaries: Dictionaries,
  scope: FieldScope,
): CustomField[] {
  return dictionaries.custom_fields.filter((field) => field.scope === scope);
}

/** Empty values of the fields marked "add to new records" */
export function defaultFieldValues(
  dictionaries: Dictionaries,
  scope: FieldScope,
): FieldValues {
  const field_values: FieldValues = {};
  for (const field of fieldsOf(dictionaries, scope)) {
    if (field.is_default) field_values[field.id] = emptyValue(field.type);
  }
  return field_values;
}

/** Form state for a new application: default fields attached, today's date */
export function newDraft(
  dictionaries: Dictionaries,
  companyId: number,
  statusId: number | null,
  today: string,
): ApplicationInput {
  const knownStatus = dictionaries.statuses.find((s) => s.id === statusId);
  return {
    company_id: companyId,
    job_title: "",
    status_id: knownStatus?.id ?? dictionaries.statuses[0]?.id ?? 0,
    vacancy_url: null,
    source_id: null,
    work_format: null,
    salary_from: null,
    salary_to: null,
    salary_currency: "RUB",
    applied_at: today,
    contact_ids: [],
    description: null,
    notes: null,
    resume_ids: [],
    field_values: defaultFieldValues(dictionaries, "application"),
  };
}

export function draftFromApplication(
  application: Application,
): ApplicationInput {
  return {
    company_id: application.company_id,
    job_title: application.job_title,
    status_id: application.status_id,
    vacancy_url: application.vacancy_url,
    source_id: application.source_id,
    work_format: application.work_format,
    salary_from: application.salary_from,
    salary_to: application.salary_to,
    salary_currency: application.salary_currency ?? "RUB",
    applied_at: application.applied_at,
    contact_ids: application.contact_ids,
    description: application.description,
    notes: application.notes,
    resume_ids: application.resume_ids,
    field_values: application.field_values,
  };
}

export function emptyValue(type: string): FieldValue {
  if (type === "checkbox") return false;
  if (type === "multiselect") return [];
  return null;
}

export function blankToNull(value: string | null): string | null {
  const trimmed = value?.trim() ?? "";
  return trimmed === "" ? null : trimmed;
}

/** String custom field values: blank becomes null */
export function normalizeFieldValues(values: FieldValues): FieldValues {
  const field_values: FieldValues = {};
  for (const [id, value] of Object.entries(values)) {
    field_values[id] = typeof value === "string" ? blankToNull(value) : value;
  }
  return field_values;
}

/** The request body: blank strings become null, currency only with a salary */
export function toInput(draft: ApplicationInput): ApplicationInput {
  const hasSalary = draft.salary_from !== null || draft.salary_to !== null;
  return {
    ...draft,
    job_title: draft.job_title.trim(),
    vacancy_url: blankToNull(draft.vacancy_url),
    description: blankToNull(draft.description),
    notes: blankToNull(draft.notes),
    applied_at: blankToNull(draft.applied_at),
    salary_currency: hasSalary ? draft.salary_currency : null,
    field_values: normalizeFieldValues(draft.field_values),
  };
}

/** "12" → 12, "" → null; the input keeps whatever the user typed */
export function parseNumber(text: string): number | null {
  if (text.trim() === "") return null;
  const value = Number(text);
  return Number.isFinite(value) ? value : null;
}
