import { describe, expect, it } from "vitest";
import { newContact, toCompanyInput } from "./companyDraft";
import { toInput } from "./applicationDraft";
import { mergeFresh } from "./mergeFresh";
import type { ApplicationInput, CompanyInput } from "./types";

const application = (
  patch: Partial<ApplicationInput> = {},
): ApplicationInput => ({
  company_id: 3,
  job_title: "Go developer",
  status_id: 1,
  vacancy_url: null,
  source_id: null,
  work_format: null,
  salary_from: null,
  salary_to: null,
  salary_currency: "RUB",
  applied_at: "2026-12-01",
  contact_ids: [],
  description: null,
  notes: null,
  resume_ids: [],
  field_values: {},
  ...patch,
});

const merge = (
  draft: ApplicationInput,
  base: ApplicationInput,
  fresh: ApplicationInput,
) => mergeFresh(draft, toInput(base), fresh, toInput);

describe("mergeFresh", () => {
  it("APP-13 takes every change made elsewhere into a form nobody touched", () => {
    const fresh = application({
      status_id: 2,
      salary_from: 100,
      salary_currency: "USD",
    });
    expect(merge(application(), application(), fresh)).toEqual(fresh);
  });

  it("APP-13 keeps what is being typed and still follows the other fields", () => {
    const draft = application({ notes: "called back " });
    const fresh = application({ status_id: 2, notes: "other tab" });
    expect(merge(draft, application(), fresh)).toEqual(
      application({ status_id: 2, notes: "called back " }),
    );
  });

  it("leaves the draft alone when the server's copy did not change", () => {
    const draft = application({ job_title: "Go developer ", notes: "" });
    expect(merge(draft, application(), application())).toEqual(draft);
  });

  it("merges custom fields one by one", () => {
    const base = application({ field_values: { 1: "a", 2: "b", 3: "c" } });
    const draft = application({ field_values: { 1: "typed", 2: "b", 3: "c" } });
    const fresh = application({ field_values: { 1: "x", 2: "y", 4: "new" } });
    expect(merge(draft, base, fresh).field_values).toEqual({
      1: "typed",
      2: "y",
      4: "new",
    });
  });

  it("keeps a custom field that was taken off the form", () => {
    const base = application({ field_values: { 1: "a" } });
    expect(
      merge(application(), base, application({ field_values: { 1: "a" } }))
        .field_values,
    ).toEqual({});
  });

  it("never mixes the contacts of two companies", () => {
    const moved = application({ company_id: 5 });
    const fresh = application({ contact_ids: [31] });
    expect(merge(moved, application(), fresh)).toEqual(moved);

    const base = application({ contact_ids: [31, 32] });
    const picked = application({ contact_ids: [31] });
    const elsewhere = application({ company_id: 5, contact_ids: [51] });
    expect(merge(picked, base, elsewhere)).toEqual(picked);
  });

  it("shows what a save stored instead of what was sent, later edits stay", () => {
    const sent = application({
      vacancy_url: "https://example.com/1?utm_source=a",
    });
    const typedSince = { ...sent, notes: "typed while saving" };
    const stored = application({ vacancy_url: "https://example.com/1" });
    expect(merge(typedSince, sent, stored)).toEqual(
      application({
        vacancy_url: "https://example.com/1",
        notes: "typed while saving",
      }),
    );
  });

  it("keeps an empty contact row that was just added", () => {
    const company: CompanyInput = {
      name: "Acme",
      website: null,
      country: null,
      city: null,
      about: null,
      notes: null,
      contacts: [{ id: 1, key: "id-1", name: "Anna", value: null }],
      field_values: {},
    };
    const draft = { ...company, contacts: [...company.contacts, newContact()] };
    const fresh = { ...company, city: "Berlin" };
    expect(
      mergeFresh(draft, toCompanyInput(company), fresh, toCompanyInput),
    ).toEqual({ ...draft, city: "Berlin" });
  });
});
