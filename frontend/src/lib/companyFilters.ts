// Companies tab filters, stored in the page URL like the board's:
// ?q=…&country=Россия&country=Сербия&cf.4=7,8&sort=city&dir=desc
// Countries are repeated, not joined: a name may have a comma ("Корея, Республика")

import {
  parseCustomFilters,
  type ListCodec,
  type Params,
  type Sort,
} from "./filters";

export const COMPANY_SORT_KEYS = [
  "name",
  "country",
  "city",
  "applications_count",
  "created_at",
  "updated_at",
] as const;
export type CompanySortKey = (typeof COMPANY_SORT_KEYS)[number];
export type CompanySort = Sort<CompanySortKey>;

export type CompanyFilters = {
  q: string;
  country: string[];
  /** custom field id → option ids, or "1"/"0" for a checkbox */
  cf: Record<string, string[]>;
};

export const EMPTY_COMPANY_FILTERS: CompanyFilters = {
  q: "",
  country: [],
  cf: {},
};

function isCompanySortKey(value: string): value is CompanySortKey {
  return (COMPANY_SORT_KEYS as readonly string[]).includes(value);
}

export function parseCompanyFilters(params: Params): CompanyFilters {
  return {
    q: params.get("q") ?? "",
    country: params.getAll("country").filter(Boolean),
    cf: parseCustomFilters(params),
  };
}

export function parseCompanySort(params: Params): CompanySort {
  const key = params.get("sort") ?? "";
  return {
    key: isCompanySortKey(key) ? key : "name",
    dir: params.get("dir") === "desc" ? "desc" : "asc",
  };
}

export function companySearchParams(
  filters: CompanyFilters,
  sort: CompanySort,
): string {
  const params = new URLSearchParams();
  if (filters.q.trim()) params.set("q", filters.q.trim());
  for (const country of filters.country) params.append("country", country);
  for (const [fieldId, values] of Object.entries(filters.cf)) {
    if (values.length > 0) params.set(`cf.${fieldId}`, values.join(","));
  }
  if (sort.key !== "name") params.set("sort", sort.key);
  if (sort.dir === "desc") params.set("dir", "desc");
  return params.toString();
}

/** Query of GET /api/companies (.agents/memory/api.md, "Companies") */
export function companyApiQuery(
  filters: CompanyFilters,
  sort: CompanySort,
): Record<string, string | string[]> {
  const query: Record<string, string | string[]> = {
    q: filters.q.trim(),
    country: filters.country,
    sort: sort.key,
    dir: sort.dir,
  };
  for (const [fieldId, values] of Object.entries(filters.cf)) {
    query[`cf[${fieldId}]`] = values;
  }
  return query;
}

export function countCompanyFilters(filters: CompanyFilters): number {
  return [
    filters.country.length > 0,
    ...Object.values(filters.cf).map((values) => values.length > 0),
  ].filter(Boolean).length;
}

export const COMPANY_LIST: ListCodec<CompanyFilters, CompanySort> = {
  parseFilters: parseCompanyFilters,
  parseSort: parseCompanySort,
  toSearchParams: companySearchParams,
};
