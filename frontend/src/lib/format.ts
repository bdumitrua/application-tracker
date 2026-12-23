import { CURRENCY_SYMBOLS } from "./labels";
import { SAFE_URL, TRAILING_SLASH, URL_PREFIX } from "./regex";
import type { ApplicationBase, CustomField, FieldValue } from "./types";

const numberFormat = new Intl.NumberFormat("ru-RU");
const dateFormat = new Intl.DateTimeFormat("ru-RU", {
  day: "numeric",
  month: "short",
  year: "numeric",
});
const dateTimeFormat = new Intl.DateTimeFormat("ru-RU", {
  day: "numeric",
  month: "short",
  hour: "2-digit",
  minute: "2-digit",
});

/** "150 000 – 200 000 ₽", "от 150 000 ₽", "до 200 000 $", or null */
export function formatSalary(
  application: Pick<
    ApplicationBase,
    "salary_from" | "salary_to" | "salary_currency"
  >,
): string | null {
  const {
    salary_from: from,
    salary_to: to,
    salary_currency: currency,
  } = application;
  if (from === null && to === null) return null;
  const symbol = currency ? ` ${CURRENCY_SYMBOLS[currency]}` : "";
  if (from !== null && to !== null) {
    return from === to
      ? `${numberFormat.format(from)}${symbol}`
      : `${numberFormat.format(from)} – ${numberFormat.format(to)}${symbol}`;
  }
  if (from !== null) return `от ${numberFormat.format(from)}${symbol}`;
  return `до ${numberFormat.format(to ?? 0)}${symbol}`;
}

/** "12 нояб. 2026 г." from "2026-11-12"; parsed as a local date, not UTC */
export function formatDate(value: string | null): string | null {
  if (!value) return null;
  const [year, month, day] = value.slice(0, 10).split("-").map(Number);
  if (!year || !month || !day) return value;
  return dateFormat.format(new Date(year, month - 1, day));
}

export function formatDateTime(value: string): string {
  return dateTimeFormat.format(new Date(value));
}

export function todayIso(): string {
  const now = new Date();
  const pad = (n: number) => String(n).padStart(2, "0");
  return `${now.getFullYear()}-${pad(now.getMonth() + 1)}-${pad(now.getDate())}`;
}

/** The URL itself when it is safe for href, otherwise null */
export function safeHref(value: string | null | undefined): string | null {
  if (!value) return null;
  return SAFE_URL.test(value.trim()) ? value.trim() : null;
}

/** "hh.ru/vacancy/123" — a short text for a link */
export function shortUrl(value: string): string {
  return value.replace(URL_PREFIX, "").replace(TRAILING_SLASH, "");
}

/** Human text of a custom field value, or null when it is empty */
export function formatFieldValue(
  field: CustomField,
  value: FieldValue | undefined,
): string | null {
  if (value === null || value === undefined || value === "") return null;
  const label = (id: number) =>
    field.options.find((option) => option.id === id)?.label;
  switch (field.type) {
    case "checkbox":
      return value === true ? "Да" : "Нет";
    case "radio":
    case "select":
      return typeof value === "number" ? (label(value) ?? null) : null;
    case "multiselect": {
      if (!Array.isArray(value) || value.length === 0) return null;
      return value
        .map(label)
        .filter((text): text is string => Boolean(text))
        .join(", ");
    }
    case "number":
      return typeof value === "number"
        ? numberFormat.format(value)
        : String(value);
    case "date":
      return formatDate(String(value));
    default:
      return String(value);
  }
}

export function pluralize(
  count: number,
  one: string,
  few: string,
  many: string,
): string {
  const mod10 = count % 10;
  const mod100 = count % 100;
  if (mod10 === 1 && mod100 !== 11) return one;
  if (mod10 >= 2 && mod10 <= 4 && (mod100 < 12 || mod100 > 14)) return few;
  return many;
}
