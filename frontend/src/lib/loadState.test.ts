import { QueryClient, QueryObserver } from "@tanstack/react-query";
import { afterEach, describe, expect, it, vi } from "vitest";
import { blockingError, editorState } from "./loadState";

const KEY = ["application", 7];
const noRetry = { retry: false, staleTime: 10_000 };

const stops: (() => void)[] = [];
afterEach(() => stops.splice(0).forEach((stop) => stop()));

/** A screen that asks for the record, over a client that may have it cached */
function open(client: QueryClient, queryFn: () => Promise<string>) {
  const observer = new QueryObserver(client, {
    queryKey: KEY,
    queryFn,
    ...noRetry,
  });
  stops.push(observer.subscribe(() => {}));
  return observer;
}

const known = { data: "dictionaries", error: null };

describe("editorState", () => {
  it("opens at once from a copy that is still current", () => {
    const client = new QueryClient();
    client.setQueryData(KEY, "stage 1");
    const screen = open(client, async () => "stage 2");
    expect(editorState(false, [screen.getCurrentResult()], [known])).toEqual({
      kind: "ready",
    });
  });

  it("APP-13 waits for the fresh record when the cached one was changed elsewhere", async () => {
    const client = new QueryClient();
    client.setQueryData(KEY, "stage 1");
    await client.invalidateQueries({ queryKey: KEY });
    const screen = open(client, async () => "stage 2");
    expect(editorState(false, [screen.getCurrentResult()], [known])).toEqual({
      kind: "loading",
    });

    await vi.waitFor(() =>
      expect(screen.getCurrentResult().data).toBe("stage 2"),
    );
    expect(editorState(false, [screen.getCurrentResult()], [known])).toEqual({
      kind: "ready",
    });
  });

  it("APP-13 does not open from an old copy when the fresh one failed to load, a retry does", async () => {
    const client = new QueryClient();
    const failure = new Error("network");
    client.setQueryData(KEY, "stage 1");
    await client.invalidateQueries({ queryKey: KEY });
    const answer = vi.fn<() => Promise<string>>();
    answer.mockRejectedValueOnce(failure).mockResolvedValueOnce("stage 2");
    const screen = open(client, answer);
    await vi.waitFor(() =>
      expect(screen.getCurrentResult().error).toBe(failure),
    );
    expect(editorState(false, [screen.getCurrentResult()], [known])).toEqual({
      kind: "error",
      error: failure,
    });

    const retried = screen.refetch();
    expect(editorState(false, [screen.getCurrentResult()], [known])).toEqual({
      kind: "loading",
    });
    await retried;
    expect(editorState(false, [screen.getCurrentResult()], [known])).toEqual({
      kind: "ready",
    });
  });

  it("APP-13 keeps an open editor while a background refetch runs and after it fails", async () => {
    const client = new QueryClient();
    client.setQueryData(KEY, "stage 1");
    const screen = open(client, () => Promise.reject(new Error("network")));
    const refetched = client.invalidateQueries({ queryKey: KEY });
    expect(screen.getCurrentResult().isFetching).toBe(true);
    expect(editorState(true, [screen.getCurrentResult()], [known])).toEqual({
      kind: "ready",
    });

    await refetched;
    expect(screen.getCurrentResult().status).toBe("error");
    expect(editorState(true, [screen.getCurrentResult()], [known])).toEqual({
      kind: "ready",
    });
  });

  it("needs every other source to be loaded, however old it is", () => {
    const failure = new Error("network");
    expect(editorState(false, [], [{ data: undefined, error: null }])).toEqual({
      kind: "loading",
    });
    expect(
      editorState(false, [], [{ data: undefined, error: failure }]),
    ).toEqual({ kind: "error", error: failure });
    expect(editorState(false, [], [{ data: "old", error: failure }])).toEqual({
      kind: "ready",
    });
  });
});

describe("blockingError", () => {
  it("counts only an error that leaves nothing to show", () => {
    const failure = new Error("network");
    expect(blockingError({ data: [], error: failure })).toBeNull();
    expect(
      blockingError(
        { data: [], error: null },
        { data: undefined, error: failure },
      ),
    ).toBe(failure);
    expect(blockingError({ data: undefined, error: null })).toBeNull();
  });
});
