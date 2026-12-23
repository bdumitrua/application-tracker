import { expect, it, vi } from "vitest";
import { singleFlight } from "./singleFlight";

it("drops calls made while one is running, then lets the next one through", async () => {
  const run = singleFlight();
  let finish = () => {};
  const send = vi.fn(
    () =>
      new Promise<void>((resolve) => {
        finish = resolve;
      }),
  );

  const first = run(send);
  await run(send);
  await run(send);
  expect(send).toHaveBeenCalledTimes(1);

  finish();
  await first;
  void run(send);
  expect(send).toHaveBeenCalledTimes(2);
});

it("is free again after a failure", async () => {
  const run = singleFlight();
  await expect(run(() => Promise.reject(new Error("no")))).rejects.toThrow(
    "no",
  );
  const send = vi.fn(() => Promise.resolve());
  await run(send);
  expect(send).toHaveBeenCalledTimes(1);
});
