import { describe, expect, it } from "vitest";
import { inputFromDraft, type MailingDraft } from "./mailingDraft";
import { mergeMailing } from "./mailingMerge";
import type { MailingChatInput, Schedule } from "./types";

const daily: Schedule = {
  type: "interval",
  every_days: 1,
  start_date: "2026-12-01",
  weekdays: [],
  date: null,
  time: "10:00",
};
const evening: Schedule = { ...daily, time: "20:00" };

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

/** A chat as the server returns it: the id comes first */
const saved = (
  id: number,
  peer_id: string,
  extra: Partial<MailingChatInput> = {},
): MailingChatInput => ({ id, ...chat(peer_id, extra) });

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

describe("mergeMailing after a save", () => {
  it("MAIL-38 keeps the text typed while the save was running", () => {
    const sent = draft({ name: " Backend ", text: "Hi" });
    const merged = mergeMailing({ ...sent, text: "Hi there" }, sent, draft());
    expect(merged).toEqual(draft({ text: "Hi there" }));
  });

  it("MAIL-38 keeps a file added while the save was running", () => {
    const old = { id: 1, name: "a.pdf", size: 1 };
    const added = { id: 2, name: "b.pdf", size: 1 };
    const sent = draft({ files: [old] });
    const merged = mergeMailing({ ...sent, files: [old, added] }, sent, sent);
    expect(merged.files).toEqual([old, added]);
  });

  it("MAIL-38 gives new chats their ids, also the ones changed meanwhile", () => {
    const sent = draft({
      chats: [saved(7, "1"), chat("2"), chat("3", { topic_id: 1 })],
    });
    const latest = {
      ...sent,
      chats: [
        saved(7, "1"),
        chat("2", { delete_previous: true }),
        chat("3", { topic_id: 1 }),
        chat("4"),
      ],
    };
    // the server stores the general topic of a group as the group itself
    const stored = draft({
      chats: [saved(7, "1"), saved(8, "2"), saved(9, "3")],
    });
    expect(mergeMailing(latest, sent, stored).chats).toEqual([
      saved(7, "1"),
      saved(8, "2", { delete_previous: true }),
      saved(9, "3"),
      chat("4"),
    ]);
  });

  it("MAIL-38 a chat that was added and saved is no unsaved change", () => {
    const sent = draft({ chats: [chat("2")] });
    const stored = draft({ chats: [saved(8, "2")] });
    const input = inputFromDraft(mergeMailing(sent, sent, stored));
    // the form compares the bodies as JSON
    expect(JSON.stringify(input)).toBe(JSON.stringify(inputFromDraft(stored)));
  });

  it("MAIL-38 does not bring back the chats removed meanwhile", () => {
    const sent = draft({ chats: [saved(7, "1"), chat("2"), chat("3")] });
    const stored = draft({
      chats: [saved(7, "1"), saved(8, "2"), saved(9, "3")],
    });
    const latest = { ...sent, chats: [chat("2")] };
    expect(mergeMailing(latest, sent, stored).chats).toEqual([saved(8, "2")]);
  });

  it("MAIL-23 takes the pause of the server unless it was changed meanwhile", () => {
    const sent = draft({ chats: [saved(7, "1"), saved(8, "2")] });
    const latest = {
      ...sent,
      chats: [saved(7, "1"), saved(8, "2", { paused: true })],
    };
    const stored = draft({
      chats: [saved(7, "1", { paused: true }), saved(8, "2")],
    });
    expect(
      mergeMailing(latest, sent, stored).chats.map(({ paused }) => paused),
    ).toEqual([true, true]);
  });
});

describe("mergeMailing with a mailing changed elsewhere", () => {
  const base = draft({ chats: [saved(7, "1"), saved(8, "2")] });

  it("MAIL-23 shows a pause the server made while the card is open", () => {
    const stored = draft({
      chats: [saved(7, "1", { paused: true }), saved(8, "2")],
    });
    expect(mergeMailing(base, base, stored)).toEqual(stored);
  });

  it("MAIL-23 keeps the pause the user changed, a new chat and other edits", () => {
    const edited = {
      ...base,
      text: "New",
      chats: [saved(7, "1", { paused: true }), chat("3", { paused: true })],
    };
    expect(mergeMailing(edited, base, base)).toEqual(edited);
  });

  it("APP-13 takes every change into a card nobody touched", () => {
    const stored: MailingDraft = {
      name: "Backend 2",
      format: "markdown",
      send_mode: "caption",
      text: "New text",
      files: [{ id: 3, name: "cv.pdf", size: 1 }],
      schedule: evening,
      chats: [
        saved(8, "2", { own_schedule: evening }),
        saved(9, "3", { delete_previous: true }),
      ],
    };
    expect(mergeMailing(base, base, stored)).toEqual(stored);
  });

  it("APP-13 keeps the edits and takes the rest", () => {
    // chat 8 was removed here
    const edited = draft({
      text: "Typed",
      chats: [saved(7, "1", { delete_previous: true }), chat("5")],
    });
    const stored = draft({
      name: "Backend 2",
      text: "Other tab",
      schedule: evening,
      chats: [
        saved(7, "1", { own_schedule: evening }),
        saved(8, "2", { paused: true }),
        saved(9, "3"),
      ],
    });
    expect(mergeMailing(edited, base, stored)).toEqual(
      draft({
        name: "Backend 2",
        text: "Typed",
        schedule: evening,
        chats: [
          saved(7, "1", { own_schedule: evening, delete_previous: true }),
          saved(9, "3"),
          chat("5"),
        ],
      }),
    );
  });

  it("APP-13 an edited chat that was removed elsewhere is added anew", () => {
    const edited = draft({
      chats: [saved(7, "1", { delete_previous: true }), saved(8, "2")],
    });
    expect(mergeMailing(edited, base, draft()).chats).toEqual([
      chat("1", { delete_previous: true }),
    ]);
  });

  it("MAIL-10 an edited chat that was removed and added again elsewhere stays one", () => {
    const edited = {
      ...base,
      chats: base.chats.map((one) => ({ ...one, delete_previous: true })),
    };
    const again = base.chats.map((one) => ({
      ...one,
      id: 100 + (one.id ?? 0),
    }));
    expect(mergeMailing(edited, base, { ...base, chats: again }).chats).toEqual(
      again.map((one) => ({ ...one, delete_previous: true })),
    );
  });

  it("MAIL-10 a chat added both here and elsewhere stays one", () => {
    const edited = {
      ...base,
      chats: [...base.chats, chat("3", { delete_previous: true })],
    };
    const stored = {
      ...base,
      chats: [...base.chats, saved(9, "3", { own_schedule: evening })],
    };
    expect(mergeMailing(edited, base, stored).chats).toEqual([
      ...base.chats,
      saved(9, "3", { own_schedule: evening, delete_previous: true }),
    ]);
  });

  it("leaves a space being typed alone until the name changes elsewhere", () => {
    const typing = { ...base, name: "Backend " };
    expect(mergeMailing(typing, base, base).name).toBe("Backend ");
    const stored = { ...base, name: "Backend 2" };
    expect(mergeMailing(typing, base, stored).name).toBe("Backend 2");
  });

  it("a schedule switched to another type and back counts as untouched", () => {
    const switched = { ...base, schedule: { ...daily, weekdays: [1, 2] } };
    const stored = { ...base, schedule: evening };
    expect(mergeMailing(switched, base, stored).schedule).toEqual(evening);
  });
});
