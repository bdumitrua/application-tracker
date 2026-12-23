import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { api, errorMessage } from "./api";

const answer = (status: number, body?: unknown) =>
  new Response(body === undefined ? null : JSON.stringify(body), { status });

const fetchMock = vi.fn<typeof fetch>();
const assign = vi.fn();

beforeEach(() => {
  vi.stubGlobal("fetch", fetchMock);
  vi.stubGlobal("window", {
    location: { pathname: "/actions/5", search: "?a=1", hash: "", assign },
  });
});

afterEach(() => {
  vi.unstubAllGlobals();
  vi.resetAllMocks();
});

describe("a write", () => {
  it("AUTH-2 is one request without a token", async () => {
    fetchMock.mockResolvedValueOnce(answer(200, { data: { id: 7 } }));

    await expect(api.post("/sources", { name: "hh.ru" })).resolves.toEqual({
      id: 7,
    });
    expect(fetchMock.mock.calls).toEqual([
      [
        "/api/sources",
        {
          method: "POST",
          headers: {
            Accept: "application/json",
            "Content-Type": "application/json",
          },
          body: '{"name":"hh.ru"}',
        },
      ],
    ]);
  });
});

describe("the message of a failure", () => {
  it.each([
    [422, { message: "Такой email уже занят" }, "Такой email уже занят"],
    [
      503,
      { message: "Ошибка Telegram: MEDIA_EMPTY" },
      "Ошибка Telegram: MEDIA_EMPTY",
    ],
    [503, undefined, "Сервис временно недоступен"],
    [
      500,
      { message: "sql: no rows" },
      "Что-то пошло не так. Попробуйте ещё раз",
    ],
  ])("%i with %j", async (status, body, text) => {
    fetchMock.mockResolvedValueOnce(answer(status, body));
    await expect(api.post("/x", {}).catch(errorMessage)).resolves.toBe(text);
  });
});

describe("a 401", () => {
  it("AUTH-1 is confirmed by /user, then leads to the login page", async () => {
    fetchMock.mockResolvedValue(answer(401));

    await expect(api.get("/actions")).rejects.toMatchObject({ status: 401 });
    expect(fetchMock.mock.calls.map(([url]) => url)).toEqual([
      "/api/actions",
      "/api/user",
    ]);
    expect(assign).toHaveBeenCalledExactlyOnceWith(
      "/login?next=%2Factions%2F5%3Fa%3D1",
    );
  });

  it("AUTH-1 stays on the page when the session is alive", async () => {
    fetchMock
      .mockResolvedValueOnce(answer(401))
      .mockResolvedValueOnce(answer(200, { data: { id: 1 } }));

    await expect(api.get("/actions")).rejects.toMatchObject({ status: 401 });
    expect(assign).not.toHaveBeenCalled();
  });
});
