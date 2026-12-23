import {
  blankToNull,
  defaultFieldValues,
  normalizeFieldValues,
} from "./applicationDraft";
import type {
  Company,
  CompanyInput,
  ContactInput,
  Dictionaries,
} from "./types";

export function newCompanyDraft(
  dictionaries: Dictionaries,
  name: string,
): CompanyInput {
  return {
    name,
    website: null,
    country: null,
    city: null,
    about: null,
    notes: null,
    contacts: [],
    field_values: defaultFieldValues(dictionaries, "company"),
  };
}

export function draftFromCompany(company: Company): CompanyInput {
  return {
    name: company.name,
    website: company.website,
    country: company.country,
    city: company.city,
    about: company.about,
    notes: company.notes,
    contacts: company.contacts.map(({ id, name, value }) => ({
      id,
      key: `id-${id}`,
      name,
      value,
    })),
    field_values: company.field_values,
  };
}

/** A form contact and a saved one hold the same text */
export function isSameContact(row: ContactInput, saved: ContactInput): boolean {
  return (
    row.name.trim() === saved.name && blankToNull(row.value) === saved.value
  );
}

/** An empty row is not sent */
function isFilledContact(contact: ContactInput): boolean {
  return contact.name.trim() !== "" || blankToNull(contact.value) !== null;
}

/** The React key of a contact row, new or saved */
export function contactKey(contact: ContactInput): string {
  return contact.key ?? `id-${contact.id}`;
}

/**
 * The API counts contacts in the request, where empty rows are missing:
 * "contacts.0.name" → "contacts.<row key>.name", which also stays with its row
 * when the rows move.
 */
export function contactErrorPath(
  path: string,
  contacts: ContactInput[],
): string {
  const [list, index, ...rest] = path.split(".");
  if (list !== "contacts" || index === undefined) return path;
  const row = contacts.filter(isFilledContact)[Number(index)];
  return row ? [list, contactKey(row), ...rest].join(".") : path;
}

/** The request body: blank strings become null, empty contacts are dropped */
export function toCompanyInput(draft: CompanyInput): CompanyInput {
  return {
    ...draft,
    name: draft.name.trim(),
    website: blankToNull(draft.website),
    country: blankToNull(draft.country),
    city: blankToNull(draft.city),
    about: blankToNull(draft.about),
    notes: blankToNull(draft.notes),
    contacts: draft.contacts
      .filter(isFilledContact)
      .map(({ key: _key, ...contact }) => ({
        ...contact,
        name: contact.name.trim(),
        value: blankToNull(contact.value),
      })),
    field_values: normalizeFieldValues(draft.field_values),
  };
}

/** "Белград, Сербия" — city first, either part may be missing */
export function companyPlace(company: {
  country: string | null;
  city: string | null;
}): string | null {
  return [company.city, company.country].filter(Boolean).join(", ") || null;
}

let nextContactKey = 1;

export function newContact(): ContactInput {
  return { key: `new-${nextContactKey++}`, name: "", value: null };
}

/** The list with the item at `index` moved by `delta` places, clamped */
export function moveItem<T>(list: T[], index: number, delta: number): T[] {
  const target = Math.min(Math.max(index + delta, 0), list.length - 1);
  if (target === index) return list;
  const next = [...list];
  next.splice(target, 0, ...next.splice(index, 1));
  return next;
}

const MAX_MATCHES = 8;

/** Companies whose name contains the text, and the one equal to it */
export function matchCompanies(
  companies: { id: number; name: string }[],
  text: string,
): { matches: { id: number; name: string }[]; exactId: number | null } {
  const needle = text.trim().toLocaleLowerCase("ru");
  const matches = companies
    .filter((c) => c.name.toLocaleLowerCase("ru").includes(needle))
    .slice(0, MAX_MATCHES);
  const exact = needle
    ? companies.find((c) => c.name.toLocaleLowerCase("ru") === needle)
    : undefined;
  return { matches, exactId: exact?.id ?? null };
}
