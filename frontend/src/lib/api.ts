// The only place that talks to the backend: every failure becomes an ApiError

import { loginPath } from "./auth";
import type { Page } from "./types";

export class ApiError extends Error {
  readonly status: number;
  readonly fieldErrors: Record<string, string[]>;

  constructor(
    message: string,
    status: number,
    fieldErrors: Record<string, string[]> = {},
  ) {
    super(message);
    this.status = status;
    this.fieldErrors = fieldErrors;
  }
}

type Query = Record<
  string,
  string | number | (string | number)[] | null | undefined
>;

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === "object" && value !== null;
}

function toQueryString(query: Query | undefined): string {
  if (!query) return "";
  const params = new URLSearchParams();
  for (const [key, value] of Object.entries(query)) {
    if (value === null || value === undefined || value === "") continue;
    if (Array.isArray(value)) {
      value.forEach((v) => params.append(`${key}[]`, String(v)));
    } else {
      params.append(key, String(value));
    }
  }
  const text = params.toString();
  return text ? `?${text}` : "";
}

function fallbackMessage(status: number): string {
  if (status === 404) return "Запись не найдена";
  if (status === 422) return "Проверьте заполнение полей";
  if (status === 503) return "Сервис временно недоступен";
  return "Что-то пошло не так. Попробуйте ещё раз";
}

/** A 503 of this API says what is wrong with Telegram; other 5xx are not worded for the user */
function isWorded(status: number): boolean {
  return status < 500 || status === 503;
}

async function toError(response: Response): Promise<ApiError> {
  const body: unknown = await response.json().catch(() => null);
  if (!isRecord(body)) {
    return new ApiError(fallbackMessage(response.status), response.status);
  }
  const message =
    typeof body.message === "string" &&
    body.message &&
    isWorded(response.status)
      ? body.message
      : fallbackMessage(response.status);
  const fieldErrors: Record<string, string[]> = {};
  if (isRecord(body.errors)) {
    for (const [field, messages] of Object.entries(body.errors)) {
      if (Array.isArray(messages)) fieldErrors[field] = messages.map(String);
    }
  }
  return new ApiError(message, response.status, fieldErrors);
}

/** The session owner is /user: a 401 elsewhere is confirmed there before leaving for the login page */
async function handleUnauthorized(path: string): Promise<void> {
  if (path === "/login") return;
  if (path !== "/user") {
    const check = await fetch("/api/user", {
      headers: { Accept: "application/json" },
    }).catch(() => null);
    if (check === null || check.status !== 401) return;
  }
  window.location.assign(loginPath(window.location));
}

/** The parsed body as sent, or undefined for 204 */
async function send(
  method: string,
  path: string,
  body?: unknown,
  query?: Query,
): Promise<unknown> {
  let response: Response;
  try {
    response = await fetch(`/api${path}${toQueryString(query)}`, {
      method,
      headers: {
        Accept: "application/json",
        // FormData sets its own multipart boundary
        ...(body === undefined || body instanceof FormData
          ? {}
          : { "Content-Type": "application/json" }),
      },
      body:
        body === undefined || body instanceof FormData
          ? body
          : JSON.stringify(body),
    });
  } catch {
    throw new ApiError("Нет связи с сервером", 0);
  }
  if (response.status === 401) await handleUnauthorized(path);
  if (!response.ok) throw await toError(response);
  if (response.status === 204) return undefined;
  return response.json();
}

async function request<T>(
  method: string,
  path: string,
  body?: unknown,
  query?: Query,
): Promise<T> {
  const payload = await send(method, path, body, query);
  // success bodies are wrapped in `data`
  return (isRecord(payload) && "data" in payload ? payload.data : payload) as T;
}

export const api = {
  get: <T>(path: string, query?: Query) =>
    request<T>("GET", path, undefined, query),
  post: <T>(path: string, body: unknown) => request<T>("POST", path, body),
  put: <T>(path: string, body: unknown) => request<T>("PUT", path, body),
  patch: <T>(path: string, body: unknown) => request<T>("PATCH", path, body),
  delete: (path: string) => request<void>("DELETE", path),
  /** One page of a list: rows in `data`, page numbers in `meta` */
  getPage: <T>(path: string, query?: Query) =>
    send("GET", path, undefined, query) as Promise<Page<T>>,
};

export function errorMessage(error: unknown): string {
  return error instanceof ApiError
    ? error.message
    : "Что-то пошло не так. Попробуйте ещё раз";
}
