import { describe, expect, it } from "vitest";
import { followPauses, mergeSaved } from "./mailingMerge";
import type { MailingDraft } from "./mailingDraft";
import type { MailingChatInput, Schedule } from "./types";

const daily: Schedule = {
  type: "interval",
  every_days: 1,
  start_date: "2026-12-01",
  weekdays: [],
  date: null,
  time: "10:00",
};

const chat = (
  peer_id: string,
  extra: Partial<MailingChatInput> = {},
): MailingChatInput => ({
  peer_id,
  title: `Chat ${peer_id}`,
  type: "channel",
  username: null,
  topic_id: null,
  topic_title: null,
  own_schedule: null,
  delete_previous: false,
  paused: false,
  ...extra,
});

const draft = (extra: Partial<MailingDraft> = {}): MailingDraft => ({
  name: "Backend",
  format: "plain",
  send_mode: "text",
  text: "Hi",
  files: [],
  schedule: daily,
  chats: [],
  ...extra,
});

describe("mergeSaved", () => {
  it("MAIL-38 keeps the text typed while the save was running", () => {
    const sent = draft({ name: " Backend ", text: "Hi" });
    const merged = mergeSaved({ ...sent, text: "Hi there" }, sent, draft());
    expect(merged).toEqual(draft({ text: "Hi there" }));
  });

  it("MAIL-38 keeps a file added while the save was running", () => {
    const old = { id: 1, name: "a.pdf", size: 1 };
    const added = { id: 2, name: "b.pdf", size: 1 };
    const sent = draft({ files: [old] });
    const merged = mergeSaved({ ...sent, files: [old, added] }, sent, sent);
    expect(merged.files).toEqual([old, added]);
  });

  it("MAIL-38 gives new chats their ids, also the ones changed meanwhile", () => {
    const sent = draft({
      chats: [chat("1", { id: 7 }), chat("2"), chat("3", { topic_id: 1 })],
    });
    const latest = {
      ...sent,
      chats: [
        chat("1", { id: 7 }),
        chat("2", { delete_previous: true }),
        chat("3", { topic_id: 1 }),
        chat("4"),
      ],
    };
    // the server stores the general topic of a group as the group itself
    const stored = draft({
      chats: [chat("1", { id: 7 }), chat("2", { id: 8 }), chat("3", { id: 9 })],
    });
    expect(mergeSaved(latest, sent, stored).chats).toEqual([
      chat("1", { id: 7 }),
      chat("2", { id: 8, delete_previous: true }),
      chat("3", { id: 9 }),
      chat("4"),
    ]);
  });

  it("MAIL-38 does not bring back a chat removed meanwhile", () => {
    const sent = draft({ chats: [chat("1", { id: 7 }), chat("2")] });
    const stored = draft({
      chats: [chat("1", { id: 7 }), chat("2", { id: 8 })],
    });
    const latest = { ...sent, chats: [chat("2")] };
    expect(mergeSaved(latest, sent, stored).chats).toEqual([
      chat("2", { id: 8 }),
    ]);
  });

  it("MAIL-23 takes the pause of the server unless it was changed meanwhile", () => {
    const sent = draft({ chats: [chat("1", { id: 7 }), chat("2", { id: 8 })] });
    const latest = {
      ...sent,
      chats: [chat("1", { id: 7 }), chat("2", { id: 8, paused: true })],
    };
    const stored = draft({
      chats: [chat("1", { id: 7, paused: true }), chat("2", { id: 8 })],
    });
    expect(
      mergeSaved(latest, sent, stored).chats.map(({ paused }) => paused),
    ).toEqual([true, true]);
  });
});

describe("followPauses", () => {
  const base = draft({ chats: [chat("1", { id: 7 }), chat("2", { id: 8 })] });

  it("MAIL-23 shows a pause the server made while the card is open", () => {
    const next = followPauses(base, base, [
      { id: 7, paused: true },
      { id: 8, paused: false },
    ]);
    expect(next.chats.map(({ paused }) => paused)).toEqual([true, false]);
  });

  it("MAIL-23 keeps the pause the user changed, a new chat and other edits", () => {
    const edited = {
      ...base,
      text: "New",
      chats: [chat("1", { id: 7, paused: true }), chat("3", { paused: true })],
    };
    expect(followPauses(edited, base, [{ id: 7, paused: false }])).toEqual(
      edited,
    );
  });
});
