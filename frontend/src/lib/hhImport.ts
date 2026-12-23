// Import of an hh.ru vacancy: the bookmarklet only collects raw page data,
// every rule of reading it lives here so it can change without reinstalling
import { companyPlace } from "./companyDraft";
import { formatSalary } from "./format";
import {
  COUNTRY_CODE,
  DIGIT_GROUP_SPACE,
  EUR_MARK,
  HH_EMPLOYER_PATH,
  HH_VACANCY_PATH,
  HYBRID_WORK,
  NON_DIGITS,
  OFFICE_WORK,
  REMOTE_WORK,
  RUB_MARK,
  SALARY_UP_TO,
  USD_MARK,
  WHITESPACE_RUN,
} from "./regex";
import type { Currency, WorkFormat } from "./types";

export type HhImportInput = {
  vacancy_id: string;
  job_title: string;
  company_name: string;
  employer_id: string | null;
  country: string | null;
  city: string | null;
  work_format: WorkFormat | null;
  salary_from: number | null;
  salary_to: number | null;
  salary_currency: Currency | null;
};

type Salary = Pick<
  HhImportInput,
  "salary_from" | "salary_to" | "salary_currency"
>;

const NO_SALARY: Salary = {
  salary_from: null,
  salary_to: null,
  salary_currency: null,
};

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === "object" && value !== null && !Array.isArray(value);
}

function record(value: unknown): Record<string, unknown> {
  return isRecord(value) ? value : {};
}

function text(value: unknown): string | null {
  if (typeof value !== "string" && typeof value !== "number") return null;
  const clean = String(value).replace(WHITESPACE_RUN, " ").trim();
  return clean === "" ? null : clean;
}

function amount(value: unknown): number | null {
  return typeof value === "number" && Number.isInteger(value) && value >= 0
    ? value
    : null;
}

function currencyCode(code: unknown): Currency | null {
  if (code === "RUR" || code === "RUB") return "RUB";
  if (code === "USD" || code === "EUR") return code;
  return null;
}

function currencyOfText(salaryText: string): Currency | null {
  if (RUB_MARK.test(salaryText)) return "RUB";
  if (USD_MARK.test(salaryText)) return "USD";
  if (EUR_MARK.test(salaryText)) return "EUR";
  return null;
}

/** A salary we cannot store in full (unknown currency) is dropped whole. */
function salaryOfPosting(posting: Record<string, unknown>): Salary | null {
  const base = record(posting.baseSalary);
  const value = record(base.value);
  const currency = currencyCode(base.currency);
  const from = amount(value.minValue) ?? amount(value.value);
  const to = amount(value.maxValue);
  if (currency === null || (from === null && to === null)) return null;
  return { salary_from: from, salary_to: to, salary_currency: currency };
}

function salaryOfText(salaryText: string | null): Salary {
  if (salaryText === null) return NO_SALARY;
  const currency = currencyOfText(salaryText);
  const numbers = salaryText
    .replace(DIGIT_GROUP_SPACE, "")
    .split(NON_DIGITS)
    .filter((part) => part !== "")
    .map(Number);
  const [first, second] = numbers;
  if (currency === null || first === undefined) return NO_SALARY;
  if (second !== undefined) {
    return {
      salary_from: first,
      salary_to: second,
      salary_currency: currency,
    };
  }
  const isUpperBound = SALARY_UP_TO.test(salaryText);
  return {
    salary_from: isUpperBound ? null : first,
    salary_to: isUpperBound ? first : null,
    salary_currency: currency,
  };
}

/** Only one recognised format counts; "удалённо, гибрид" stays unknown. */
function workFormatOf(workFormatText: string | null): WorkFormat | null {
  if (workFormatText === null) return null;
  const found: WorkFormat[] = [];
  if (REMOTE_WORK.test(workFormatText)) found.push("remote");
  if (HYBRID_WORK.test(workFormatText)) found.push("hybrid");
  if (OFFICE_WORK.test(workFormatText)) found.push("office");
  return found.length === 1 ? (found[0] ?? null) : null;
}

function countryName(code: unknown): string | null {
  if (typeof code !== "string" || !COUNTRY_CODE.test(code)) return null;
  return new Intl.DisplayNames(["ru"], { type: "region" }).of(code) ?? null;
}

function firstMatch(pattern: RegExp, value: unknown): string | null {
  return typeof value === "string" ? (pattern.exec(value)?.[1] ?? null) : null;
}

/** Raw page data from the bookmarklet → the import request, or null when it is not a vacancy. */
export function toHhImportInput(raw: unknown): HhImportInput | null {
  if (!isRecord(raw)) return null;
  const posting = record(raw.posting);
  const address = record(record(posting.jobLocation).address);

  const vacancyId =
    text(record(posting.identifier).value) ??
    firstMatch(HH_VACANCY_PATH, raw.url);
  const jobTitle = text(posting.title) ?? text(raw.title);
  const companyName =
    text(record(posting.hiringOrganization).name) ?? text(raw.companyName);
  if (vacancyId === null || jobTitle === null || companyName === null) {
    return null;
  }

  return {
    vacancy_id: vacancyId,
    job_title: jobTitle,
    company_name: companyName,
    employer_id: firstMatch(HH_EMPLOYER_PATH, raw.employerHref),
    country: countryName(address.addressCountry),
    city: text(address.addressLocality),
    work_format: workFormatOf(text(raw.workFormatText)),
    ...(salaryOfPosting(posting) ?? salaryOfText(text(raw.salaryText))),
  };
}

export type HhPreview = {
  company: string;
  jobTitle: string;
  salary: string | null;
  place: string | null;
  link: string;
};

/** What the import page shows before anything is added; the link is built like the server builds it */
export function hhPreview(input: HhImportInput): HhPreview {
  return {
    company: input.company_name,
    jobTitle: input.job_title,
    salary: formatSalary(input),
    place: companyPlace(input),
    link: `https://hh.ru/vacancy/${encodeURIComponent(input.vacancy_id)}`,
  };
}

/** The page data the bookmarklet put after "#" in the import URL. */
export function decodeHhPayload(hash: string): unknown {
  if (hash.length <= 1) return null;
  try {
    return JSON.parse(decodeURIComponent(hash.slice(1)));
  } catch {
    return null;
  }
}

// Runs on the hh.ru page. Kept dumb: it only collects texts, so a change of
// the reading rules above needs no reinstall. The selectors are hh.ru's
// data-qa marks; a missing one just leaves its field empty.
const BOOKMARKLET_BODY = `(function(){
var posting=null;
document.querySelectorAll('script[type="application/ld+json"]').forEach(function(s){
try{var d=JSON.parse(s.textContent);if(d&&d['@type']==='JobPosting'){delete d.description;posting=d;}}catch(e){}
});
function pick(q){var e=document.querySelector(q);return e?e.textContent:null;}
var company=document.querySelector('[data-qa="vacancy-company-name"]');
var link=company?(company.closest('a')||company.querySelector('a')):null;
var raw={url:location.href,posting:posting,title:pick('[data-qa="vacancy-title"]'),
companyName:company?company.textContent:null,employerHref:link?link.getAttribute('href'):null,
salaryText:pick('[data-qa="vacancy-salary"]'),workFormatText:pick('[data-qa="work-formats-text"]')};
var url=TRACKER+'/import/hh#'+encodeURIComponent(JSON.stringify(raw));
if(!window.open(url,'_blank'))location.href=url;
})()`;

/** The bookmarklet URL that sends the open hh.ru vacancy to the tracker at `origin`. */
export function hhBookmarklet(origin: string): string {
  const code = `var TRACKER=${JSON.stringify(origin)};${BOOKMARKLET_BODY}`;
  return `javascript:${encodeURIComponent(code)}`;
}
