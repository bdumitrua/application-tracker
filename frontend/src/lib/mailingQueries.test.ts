import { QueryObserver } from "@tanstack/react-query";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { useMailingActions } from "@/hooks/useMailingActions";
import { captureHook } from "@/testing/captureHook";
import { api } from "./api";
import { draftFromMailing, inputFromDraft } from "./mailingDraft";
import { useSaveMailing } from "./mailingQueries";
import { createQueryClient } from "./queryClient";
import { dismissToast, getToasts } from "./toast";
import type { Mailing } from "./types";

const mailing: Mailing = {
  id: 1,
  name: "Backend",
  status: "active",
  format: "plain",
  send_mode: "text",
  text: "old text",
  files: [],
  schedule: {
    type: "weekdays",
    every_days: null,
    start_date: null,
    weekdays: [1],
    date: null,
    time: "10:00",
  },
  chats: [],
  next_send_at: null,
  last_sent_at: null,
  can_delete: true,
  created_at: "2026-01-01T00:00:00Z",
  updated_at: "2026-01-01T00:00:00Z",
};

const wait = (ms: number) => vi.advanceTimersByTimeAsync(ms);
const toasts = () => getToasts().map(({ kind, text }) => `${kind}: ${text}`);
const stubFetch = (answer: (init?: RequestInit) => Promise<Response>) =>
  vi.stubGlobal(
    "fetch",
    vi.fn<typeof fetch>((_, init) => answer(init)),
  );

beforeEach(() => {
  vi.useFakeTimers();
});
afterEach(() => {
  getToasts().forEach(({ id }) => dismissToast(id));
  vi.unstubAllGlobals();
  vi.useRealTimers();
});

const actions = () =>
  captureHook(createQueryClient(), () => useMailingActions(mailing, false));
const click = (label: string) =>
  actions()
    .actions.find((action) => action.label === label)
    ?.onClick();

const COMMANDS: [string, () => void, unknown, string][] = [
  [
    "a post to oneself",
    () => click("Отправить себе в «Избранное»"),
    null,
    "Отправлено в «Избранное»",
  ],
  [
    "a send",
    () => actions().handleSendNow(),
    { queued: 2 },
    "В очереди: 2 чата",
  ],
  ["the archive", () => click("В архив"), mailing, "Рассылка в архиве"],
  ["a delete", () => actions().handleDelete(), null, "Рассылка удалена"],
];

it.each(COMMANDS)(
  "the result of %s is told after the card is left",
  async (_, run, data, text) => {
    stubFetch(async () => new Response(JSON.stringify({ data })));
    run();
    await wait(50);
    expect(toasts()).toEqual([`success: ${text}`]);
  },
);

it.each([...COMMANDS, ["a pause", () => click("Пауза"), null, ""] as const])(
  "a failure of %s is told after the card is left",
  async (_, run) => {
    stubFetch(
      async () =>
        new Response(JSON.stringify({ message: "Сбой" }), { status: 422 }),
    );
    run();
    await wait(50);
    expect(toasts()).toEqual(["error: Сбой"]);
  },
);

it("MAIL-38 a read that started before a save does not bring the old text back", async () => {
  let server = mailing;
  stubFetch(async (init) => {
    if (init?.method === "PUT") server = { ...mailing, text: "new text" };
    const data = server;
    if (init?.method === "GET") await new Promise((r) => setTimeout(r, 200));
    return new Response(JSON.stringify({ data }));
  });
  const client = createQueryClient();
  const card = new QueryObserver<Mailing>(client, {
    queryKey: ["mailing", 1],
    queryFn: () => api.get<Mailing>("/mailings/1"),
  });
  const stop = card.subscribe(() => {});
  await wait(300);
  void card.refetch();
  await wait(50);
  const save = captureHook(client, () => useSaveMailing(1));
  await save.mutateAsync(inputFromDraft(draftFromMailing(mailing)));
  const seen = new Set<string | undefined>();
  for (let i = 0; i < 50; i += 1) {
    await wait(10);
    seen.add(card.getCurrentResult().data?.text);
  }
  stop();
  expect(seen).toEqual(new Set(["new text"]));
});
