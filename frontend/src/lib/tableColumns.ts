import { fieldsOf } from "./applicationDraft";
import type { CompanySortKey } from "./companyFilters";
import { companyPlace } from "./companyDraft";
import type { SortKey } from "./filters";
import {
  formatDate,
  formatDateTime,
  formatFieldValue,
  formatSalary,
  shortUrl,
} from "./format";
import { formatWhen } from "./actionBoard";
import { ACTION_TYPE_LABELS, WORK_FORMAT_LABELS } from "./labels";
import { resumeLabel } from "./resumePicker";
import type {
  ApplicationListItem,
  CompanyListItem,
  Dictionaries,
  FieldScope,
  FieldValues,
} from "./types";

export type TableColumn<Row, K extends string> = {
  id: string;
  label: string;
  sortKey?: K;
  /** the first column: always shown, in bold */
  isPrimary?: boolean;
  /** the status cell is a badge; every other cell is text */
  kind: "status" | "text";
  text: (row: Row) => string | null;
};

export type ApplicationColumn = TableColumn<ApplicationListItem, SortKey>;
export type CompanyColumn = TableColumn<CompanyListItem, CompanySortKey>;

export const DEFAULT_COLUMNS = [
  "company",
  "job_title",
  "status",
  "next_action",
  "salary",
  "work_format",
  "source",
  "applied_at",
  "updated_at",
];

export const DEFAULT_COMPANY_COLUMNS = [
  "name",
  "place",
  "website",
  "applications",
  "updated_at",
];

function nameOf(list: { id: number; name: string }[], id: number | null) {
  return list.find((item) => item.id === id)?.name ?? null;
}

/** One column per custom field of the scope, after the base columns */
function customColumns<Row extends { field_values: FieldValues }>(
  dictionaries: Dictionaries,
  scope: FieldScope,
): TableColumn<Row, never>[] {
  return fieldsOf(dictionaries, scope).map((field) => ({
    id: `cf.${field.id}`,
    label: field.name,
    kind: "text",
    text: (row) => formatFieldValue(field, row.field_values[field.id]),
  }));
}

export function buildColumns(dictionaries: Dictionaries): ApplicationColumn[] {
  const base: ApplicationColumn[] = [
    {
      id: "company",
      label: "Компания",
      sortKey: "company",
      isPrimary: true,
      kind: "text",
      text: (a) => a.company.name,
    },
    {
      id: "job_title",
      label: "Должность",
      sortKey: "job_title",
      kind: "text",
      text: (a) => a.job_title,
    },
    {
      id: "status",
      label: "Статус",
      sortKey: "stage",
      kind: "status",
      text: (a) => nameOf(dictionaries.statuses, a.status_id),
    },
    {
      id: "next_action",
      label: "Ближайшая задача",
      kind: "text",
      text: (a) =>
        a.next_action
          ? `${ACTION_TYPE_LABELS[a.next_action.type]}: ${formatWhen(a.next_action.date, a.next_action.time, new Date()) ?? "без срока"}`
          : null,
    },
    {
      id: "salary",
      label: "Зарплата",
      sortKey: "salary_from",
      kind: "text",
      text: formatSalary,
    },
    {
      id: "work_format",
      label: "Формат",
      kind: "text",
      text: (a) => (a.work_format ? WORK_FORMAT_LABELS[a.work_format] : null),
    },
    {
      id: "location",
      label: "Локация",
      kind: "text",
      text: (a) => companyPlace(a.company),
    },
    {
      id: "source",
      label: "Источник",
      kind: "text",
      text: (a) => nameOf(dictionaries.sources, a.source_id),
    },
    {
      id: "resumes",
      label: "Резюме",
      kind: "text",
      text: (a) =>
        a.resume_ids
          .map((id) => dictionaries.resumes.find((resume) => resume.id === id))
          .map((resume) => (resume ? resumeLabel(resume) : null))
          .filter(Boolean)
          .join(", ") || null,
    },
    {
      id: "applied_at",
      label: "Дата отклика",
      sortKey: "applied_at",
      kind: "text",
      text: (a) => formatDate(a.applied_at),
    },
    {
      id: "comments",
      label: "Комментарии",
      kind: "text",
      text: (a) => (a.comments_count > 0 ? String(a.comments_count) : null),
    },
    {
      id: "created_at",
      label: "Создан",
      sortKey: "created_at",
      kind: "text",
      text: (a) => formatDateTime(a.created_at),
    },
    {
      id: "updated_at",
      label: "Обновлён",
      sortKey: "updated_at",
      kind: "text",
      text: (a) => formatDateTime(a.updated_at),
    },
  ];
  return [
    ...base,
    ...customColumns<ApplicationListItem>(dictionaries, "application"),
  ];
}

export function buildCompanyColumns(
  dictionaries: Dictionaries,
): CompanyColumn[] {
  const base: CompanyColumn[] = [
    {
      id: "name",
      label: "Компания",
      sortKey: "name",
      isPrimary: true,
      kind: "text",
      text: (c) => c.name,
    },
    {
      id: "place",
      label: "Локация",
      sortKey: "country",
      kind: "text",
      text: companyPlace,
    },
    {
      id: "website",
      label: "Сайт",
      kind: "text",
      text: (c) => (c.website ? shortUrl(c.website) : null),
    },
    {
      id: "applications",
      label: "Отклики",
      sortKey: "applications_count",
      kind: "text",
      text: (c) =>
        c.applications_count > 0 ? String(c.applications_count) : null,
    },
    {
      id: "comments",
      label: "Комментарии",
      kind: "text",
      text: (c) => (c.comments_count > 0 ? String(c.comments_count) : null),
    },
    {
      id: "created_at",
      label: "Создана",
      sortKey: "created_at",
      kind: "text",
      text: (c) => formatDateTime(c.created_at),
    },
    {
      id: "updated_at",
      label: "Обновлена",
      sortKey: "updated_at",
      kind: "text",
      text: (c) => formatDateTime(c.updated_at),
    },
  ];
  return [...base, ...customColumns<CompanyListItem>(dictionaries, "company")];
}
