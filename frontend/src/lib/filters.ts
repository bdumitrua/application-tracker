// Board/table filters live in the page URL so a view can be bookmarked and
// survives a reload. Lists are comma-separated: ?stage=1,2&cf.4=7,8

import { CUSTOM_FILTER_KEY } from "./regex";
import { WORK_FORMATS, type WorkFormat } from "./types";

export const SORT_KEYS = [
  "stage",
  "company",
  "job_title",
  "applied_at",
  "salary_from",
  "created_at",
  "updated_at",
] as const;
export type SortKey = (typeof SORT_KEYS)[number];
export type SortDir = "asc" | "desc";

export type Filters = {
  q: string;
  stage: number[];
  company: number[];
  source: number[];
  format: WorkFormat[];
  resume: number[];
  from: string;
  to: string;
  salaryMin: string;
  salaryMax: string;
  /** custom field id → option ids, or "1"/"0" for a checkbox */
  cf: Record<string, string[]>;
};

export type Sort<K extends string = SortKey> = { key: K; dir: SortDir };

export const EMPTY_FILTERS: Filters = {
  q: "",
  stage: [],
  company: [],
  source: [],
  format: [],
  resume: [],
  from: "",
  to: "",
  salaryMin: "",
  salaryMax: "",
  cf: {},
};

export type Params = Pick<URLSearchParams, "get" | "getAll" | "forEach">;

function list(params: Params, key: string): string[] {
  return (params.get(key) ?? "").split(",").filter(Boolean);
}

function ids(params: Params, key: string): number[] {
  return list(params, key)
    .map(Number)
    .filter((n) => Number.isInteger(n) && n > 0);
}

function isWorkFormat(value: string): value is WorkFormat {
  return (WORK_FORMATS as readonly string[]).includes(value);
}

function isSortKey(value: string): value is SortKey {
  return (SORT_KEYS as readonly string[]).includes(value);
}

/** Custom field filters from the page URL: ?cf.4=7,8 */
export function parseCustomFilters(params: Params): Record<string, string[]> {
  const cf: Record<string, string[]> = {};
  params.forEach((value, key) => {
    const fieldId = CUSTOM_FILTER_KEY.exec(key)?.[1];
    const values = value.split(",").filter(Boolean);
    if (fieldId && values.length > 0) cf[fieldId] = values;
  });
  return cf;
}

export function parseFilters(params: Params): Filters {
  const cf = parseCustomFilters(params);
  return {
    q: params.get("q") ?? "",
    stage: ids(params, "stage"),
    company: ids(params, "company"),
    source: ids(params, "source"),
    format: list(params, "format").filter(isWorkFormat),
    resume: ids(params, "resume"),
    from: params.get("from") ?? "",
    to: params.get("to") ?? "",
    salaryMin: params.get("smin") ?? "",
    salaryMax: params.get("smax") ?? "",
    cf,
  };
}

export function parseSort(params: Params): Sort {
  const key = params.get("sort") ?? "";
  return {
    key: isSortKey(key) ? key : "stage",
    dir: params.get("dir") === "desc" ? "desc" : "asc",
  };
}

/** Page URL params for the filters and sort; empty values are left out */
export function toSearchParams(filters: Filters, sort: Sort): string {
  const params = new URLSearchParams();
  const set = (key: string, value: string | (string | number)[]) => {
    const text = Array.isArray(value) ? value.join(",") : value.trim();
    if (text) params.set(key, text);
  };
  set("q", filters.q);
  set("stage", filters.stage);
  set("company", filters.company);
  set("source", filters.source);
  set("format", filters.format);
  set("resume", filters.resume);
  set("from", filters.from);
  set("to", filters.to);
  set("smin", filters.salaryMin);
  set("smax", filters.salaryMax);
  for (const [fieldId, values] of Object.entries(filters.cf)) {
    set(`cf.${fieldId}`, values);
  }
  if (sort.key !== "stage") set("sort", sort.key);
  if (sort.dir === "desc") set("dir", "desc");
  return params.toString();
}

/** Query of GET /api/applications (.agents/memory/api.md, "Filters") */
export function toApiQuery(
  filters: Filters,
  sort: Sort,
): Record<string, string | (string | number)[]> {
  const query: Record<string, string | (string | number)[]> = {
    q: filters.q.trim(),
    stage: filters.stage,
    company: filters.company,
    source: filters.source,
    format: filters.format,
    resume: filters.resume,
    applied_from: filters.from,
    applied_to: filters.to,
    salary_min: filters.salaryMin,
    salary_max: filters.salaryMax,
    sort: sort.key,
    dir: sort.dir,
  };
  for (const [fieldId, values] of Object.entries(filters.cf)) {
    query[`cf[${fieldId}]`] = values;
  }
  return query;
}

/** How many filter groups are set, the search text not counted */
export function countActiveFilters(filters: Filters): number {
  return [
    filters.stage.length > 0,
    filters.company.length > 0,
    filters.source.length > 0,
    filters.format.length > 0,
    filters.resume.length > 0,
    filters.from !== "" || filters.to !== "",
    filters.salaryMin !== "" || filters.salaryMax !== "",
    ...Object.values(filters.cf).map((values) => values.length > 0),
  ].filter(Boolean).length;
}

export function toggleValue<T>(values: T[], value: T): T[] {
  return values.includes(value)
    ? values.filter((v) => v !== value)
    : [...values, value];
}

/** How a list keeps its filters and sort in the page URL */
export type ListCodec<F, S> = {
  parseFilters: (params: Params) => F;
  parseSort: (params: Params) => S;
  toSearchParams: (filters: F, sort: S) => string;
};

export const APPLICATION_LIST: ListCodec<Filters, Sort> = {
  parseFilters,
  parseSort,
  toSearchParams,
};
