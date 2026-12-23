import { MutationObserver, onlineManager } from "@tanstack/react-query";
import { afterEach, expect, it, vi } from "vitest";
import { api, errorMessage } from "./api";
import { createQueryClient } from "./queryClient";

afterEach(() => {
  vi.unstubAllGlobals();
  onlineManager.setOnline(true);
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
