import {
  QueryClientProvider,
  QueryObserver,
  type QueryClient,
} from "@tanstack/react-query";
import { createElement } from "react";
import { renderToString } from "react-dom/server";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { useActionProgress } from "@/hooks/useActionProgress";
import { useBoardDrag } from "@/hooks/useBoardDrag";
import { api } from "./api";
import { keys } from "./queries";
import { createQueryClient } from "./queryClient";
import { dismissToast, getToasts } from "./toast";
import type { ApplicationListItem } from "./types";

type Card = Pick<ApplicationListItem, "id" | "status_id" | "position">;

const LIST = [...keys.applications, {}];
const wait = (ms: number) => vi.advanceTimersByTimeAsync(ms);
const json = (data: unknown, status = 200) =>
  new Response(JSON.stringify(status < 400 ? { data } : data), { status });
const toasts = () => getToasts().map(({ kind, text }) => `${kind}: ${text}`);

/** What a hook returns, with nothing left on the screen to listen: the page is gone */
function capture<T>(client: QueryClient, hook: () => T): T {
  const seen: T[] = [];
  const Probe = () => {
    seen.push(hook());
    return null;
  };
  renderToString(
    createElement(QueryClientProvider, { client }, createElement(Probe)),
  );
  const [value] = seen;
  if (value === undefined) throw new Error("the hook did not run");
  return value;
}

beforeEach(() => {
  vi.useFakeTimers();
});
afterEach(() => {
  getToasts().forEach(({ id }) => dismissToast(id));
  vi.unstubAllGlobals();
  vi.useRealTimers();
});

describe("quick moves on the board", () => {
  /** A server with two cards; the first move answers after 20 ms */
  function board(failing: number[], secondAnswersAfter = 200) {
    const server: Card[] = [
      { id: 7, status_id: 1, position: 0 },
      { id: 8, status_id: 1, position: 1 },
    ];
    const listReads = vi.fn();
    vi.stubGlobal(
      "fetch",
      vi.fn<typeof fetch>(async (url, init) => {
        const id = [7, 8].find((n) => String(url).endsWith(`/${n}/move`));
        if (init?.method !== "PATCH" || id === undefined) {
          listReads();
          return json(structuredClone(server));
        }
        await new Promise((done) =>
          setTimeout(done, id === 7 ? 20 : secondAnswersAfter),
        );
        if (failing.includes(id)) return json({ message: `Сбой ${id}` }, 422);
        const card = server.find((one) => one.id === id);
        if (card) Object.assign(card, { status_id: 2, position: 0 });
        return json(card);
      }),
    );
    const client = createQueryClient();
    client.setQueryData(LIST, structuredClone(server));
    const list = new QueryObserver<Card[]>(client, {
      queryKey: LIST,
      queryFn: () => api.get<Card[]>("/applications"),
      staleTime: Infinity,
    });
    const stop = list.subscribe(() => {});
    const { moveToStatus } = capture(client, () => useBoardDrag([], []));
    const stageOf = (id: number) =>
      list.getCurrentResult().data?.find((card) => card.id === id)?.status_id;
    return { moveToStatus, stageOf, stop, listReads };
  }

  it("the list is read again once both are answered, even at the same moment", async () => {
    const { moveToStatus, stop, listReads } = board([], 20);
    moveToStatus(7, 2);
    moveToStatus(8, 2);
    await wait(50);
    stop();
    expect(listReads).toHaveBeenCalledTimes(1);
  });

  it("the answer to the first does not throw the second card back", async () => {
    const { moveToStatus, stageOf, stop } = board([]);
    moveToStatus(7, 2);
    moveToStatus(8, 2);
    const seen: unknown[] = [];
    for (let i = 0; i < 25; i += 1) {
      await wait(10);
      seen.push(stageOf(8));
    }
    stop();
    expect(new Set(seen)).toEqual(new Set([2]));
    expect(toasts()).toEqual([]);
  });

  it("every failure is told, and a card that did not move returns at once", async () => {
    const { moveToStatus, stageOf, stop } = board([7, 8]);
    moveToStatus(7, 2);
    moveToStatus(8, 2);
    await wait(50);
    expect([stageOf(7), stageOf(8)]).toEqual([1, 2]);
    await wait(300);
    stop();
    expect([stageOf(7), stageOf(8)]).toEqual([1, 1]);
    expect(toasts()).toEqual(["error: Сбой 7", "error: Сбой 8"]);
  });
});

it("every one of several quick progress changes reports its result", async () => {
  vi.stubGlobal(
    "fetch",
    vi.fn<typeof fetch>(async (url) =>
      String(url).includes("/actions/1/")
        ? json({ message: "Сбой 1" }, 422)
        : json({ action: { id: 2 }, next: null }),
    ),
  );
  const { setProgress } = capture(createQueryClient(), useActionProgress);
  setProgress(1, "done");
  setProgress(2, "done");
  await wait(50);
  expect(toasts().sort()).toEqual(["error: Сбой 1", "success: Выполнено"]);
});
