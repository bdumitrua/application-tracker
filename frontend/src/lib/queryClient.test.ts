import {
  focusManager,
  MutationObserver,
  onlineManager,
  QueryObserver,
} from "@tanstack/react-query";
import { afterEach, expect, it, vi } from "vitest";
import { api, errorMessage } from "./api";
import { createQueryClient } from "./queryClient";

afterEach(() => {
  vi.unstubAllGlobals();
  onlineManager.setOnline(true);
  focusManager.setFocused(undefined);
  vi.useRealTimers();
});

it("a save without a network fails with a message instead of waiting", async () => {
  vi.stubGlobal(
    "fetch",
    vi.fn<typeof fetch>().mockRejectedValue(new TypeError("network")),
  );
  onlineManager.setOnline(false);
  const save = new MutationObserver(createQueryClient(), {
    mutationFn: () => api.put("/applications/7", {}),
  });
  await expect(save.mutate().catch(errorMessage)).resolves.toBe(
    "Нет связи с сервером",
  );
});

it("a page opened without a network says so instead of loading forever", async () => {
  vi.stubGlobal(
    "fetch",
    vi.fn<typeof fetch>().mockRejectedValue(new TypeError("network")),
  );
  onlineManager.setOnline(false);
  const client = createQueryClient();
  await expect(
    client
      .fetchQuery({
        queryKey: ["applications"],
        queryFn: () => api.get("/applications"),
        retry: false,
      })
      .catch(errorMessage),
  ).resolves.toBe("Нет связи с сервером");
});

it("APP-13 a return to the tab brings what was changed elsewhere", async () => {
  vi.useFakeTimers();
  const client = createQueryClient();
  client.mount();
  let server = "old";
  const screen = new QueryObserver(client, {
    queryKey: ["record"],
    queryFn: async () => server,
  });
  const stop = screen.subscribe(() => {});
  await vi.advanceTimersByTimeAsync(60_000);
  focusManager.setFocused(false);
  server = "new";
  await vi.advanceTimersByTimeAsync(60_000);
  expect(screen.getCurrentResult().data).toBe("old");
  focusManager.setFocused(true);
  await vi.advanceTimersByTimeAsync(10);
  expect(screen.getCurrentResult().data).toBe("new");
  stop();
  client.unmount();
});
