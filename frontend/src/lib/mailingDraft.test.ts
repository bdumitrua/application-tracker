import { describe, expect, it } from "vitest";
import {
  contentProblem,
  draftFromMailing,
  filterDialogs,
  inputFromDraft,
  isChatTaken,
  omitUnchangedPause,
  lengthProblem,
  scheduleSummary,
  splitMailings,
  switchScheduleType,
  type MailingDraft,
} from "./mailingDraft";
import type {
  Mailing,
  MailingChatInput,
  MailingListItem,
  Schedule,
  TelegramDialog,
} from "./types";

const weekdays: Schedule = {
  type: "weekdays",
  every_days: null,
  start_date: null,
  weekdays: [5, 1, 3],
  date: null,
  time: "10:00",
};

const chat: MailingChatInput = {
  id: 7,
  peer_id: "-1001",
  title: "Jobs",
  type: "forum",
  username: "jobs",
  topic_id: 3,
  topic_title: "Резюме",
  own_schedule: null,
  delete_previous: true,
  paused: false,
};

describe("omitUnchangedPause", () => {
  const input = (chats: MailingChatInput[]) =>
    inputFromDraft({
      name: "Backend",
      format: "plain",
      send_mode: "text",
      text: "Hi",
      files: [],
      schedule: weekdays,
      chats,
    });

  it("MAIL-23 leaves out the pause the user did not touch, so a pause after errors stays", () => {
    const body = omitUnchangedPause(input([chat]), [chat]);
    expect(body.chats[0]).not.toHaveProperty("paused");
  });

  it("MAIL-23 sends a pause the user changed", () => {
    const body = omitUnchangedPause(input([{ ...chat, paused: true }]), [chat]);
    expect(body.chats[0]).toHaveProperty("paused", true);
  });

  it("MAIL-23 sends the pause of a new chat", () => {
    const added = { ...chat, id: undefined, peer_id: "-1002" };
    const body = omitUnchangedPause(input([added]), [chat]);
    expect(body.chats[0]).toHaveProperty("paused", false);
  });
});

describe("inputFromDraft", () => {
  it("MAIL-3 trims the name, sends file ids in album order and keeps the chats", () => {
    const draft: MailingDraft = {
      name: "  Backend  ",
      format: "markdown",
      send_mode: "caption",
      text: "**Hi**\n",
      files: [
        { id: 9, name: "b.pdf", size: 1 },
        { id: 4, name: "a.pdf", size: 1 },
      ],
      schedule: { ...weekdays, every_days: 3, start_date: "2026-12-01" },
      chats: [chat],
    };
    expect(inputFromDraft(draft)).toEqual({
      name: "Backend",
      format: "markdown",
      send_mode: "caption",
      text: "**Hi**\n",
      file_ids: [9, 4],
      schedule: { ...weekdays, weekdays: [1, 3, 5] },
      chats: [chat],
    });
  });

  it("MAIL-7 sends a blank text as an empty string", () => {
    const draft = draftFromMailing(mailing({ text: "" }));
    expect(inputFromDraft({ ...draft, text: " \n " }).text).toBe("");
  });

  it("MAIL-11 drops the fields of another schedule type from a chat's own schedule", () => {
    const own: Schedule = {
      type: "once",
      every_days: 2,
      start_date: "2026-12-01",
      weekdays: [1],
      date: "2026-12-24",
      time: "09:30",
    };
    const draft = draftFromMailing(mailing({}));
    const input = inputFromDraft({
      ...draft,
      chats: [{ ...chat, own_schedule: own }],
    });
    expect(input.chats[0]?.own_schedule).toEqual({
      type: "once",
      every_days: null,
      start_date: null,
      weekdays: [],
      date: "2026-12-24",
      time: "09:30",
    });
  });
});

describe("draftFromMailing", () => {
  it("MAIL-3 keeps the chat ids so a save updates instead of creating", () => {
    const draft = draftFromMailing(mailing({}));
    expect(draft.chats[0]).toEqual(chat);
  });

  it("MAIL-38 a post that went out leaves nothing to save", () => {
    const before = mailing({});
    const after = mailing({
      status: "finished",
      next_send_at: "2026-12-30T10:00:00Z",
      last_sent_at: "2026-12-23T10:00:00Z",
      can_delete: false,
      chats: before.chats.map((entry) => ({
        ...entry,
        last_sent_at: "2026-12-23T10:00:00Z",
        next_send_at: "2026-12-30T10:00:00Z",
      })),
    });
    expect(draftFromMailing(after)).toEqual(draftFromMailing(before));
  });
});

describe("switchScheduleType", () => {
  it("MAIL-12 fills an interval with every 3 days from today", () => {
    expect(switchScheduleType(weekdays, "interval", "2026-11-26")).toEqual({
      ...weekdays,
      type: "interval",
      every_days: 3,
      start_date: "2026-11-26",
    });
  });

  it("MAIL-12 fills a one-off send with today and keeps the time", () => {
    const next = switchScheduleType(weekdays, "once", "2026-11-26");
    expect(next.date).toBe("2026-11-26");
    expect(next.time).toBe("10:00");
  });

  it("MAIL-12 starts weekdays on Monday to Friday when none were picked", () => {
    const once: Schedule = { ...weekdays, type: "once", weekdays: [] };
    expect(switchScheduleType(once, "weekdays", "2026-11-26").weekdays).toEqual(
      [1, 2, 3, 4, 5],
    );
  });
});

describe("scheduleSummary", () => {
  it.each<[Schedule, string]>([
    [
      {
        ...weekdays,
        type: "interval",
        every_days: 1,
        start_date: "2026-12-01",
      },
      "Каждый день с 1 дек. 2026 г. в 10:00",
    ],
    [
      {
        ...weekdays,
        type: "interval",
        every_days: 3,
        start_date: "2026-12-01",
      },
      "Каждые 3 дня с 1 дек. 2026 г. в 10:00",
    ],
    [weekdays, "По пн, ср, пт в 10:00"],
    [{ ...weekdays, weekdays: [1, 2, 3, 4, 5, 6, 7] }, "Каждый день в 10:00"],
    [
      { ...weekdays, type: "once", date: "2026-12-24", time: "09:05" },
      "Один раз 24 дек. 2026 г. в 09:05",
    ],
  ])("MAIL-12 describes %j", (schedule, text) => {
    expect(scheduleSummary(schedule)).toBe(text);
  });
});

describe("contentProblem", () => {
  it.each([
    ["text", false, 2, "Добавьте текст"],
    ["files", true, 0, "Добавьте файлы"],
    ["caption", false, 1, "Добавьте текст"],
    ["caption", true, 0, "Добавьте файлы"],
    ["separate", true, 0, "Добавьте файлы"],
    ["separate", true, 1, null],
    ["text", true, 0, null],
    ["files", false, 1, null],
  ] as const)(
    "MAIL-7 mode %s, text %s, %i files: %s",
    (mode, hasText, files, problem) => {
      expect(contentProblem(mode, hasText, files)).toBe(problem);
    },
  );
});

describe("lengthProblem", () => {
  it("MAIL-8 limits a caption to 1024 visible characters", () => {
    expect(lengthProblem("caption", 1024)).toBeNull();
    expect(lengthProblem("caption", 1025)).toBe(
      "Подпись к файлам не длиннее 1024 символов, выберите «Текст и файлы отдельно»",
    );
  });

  it.each(["text", "separate"] as const)(
    "MAIL-8 limits the text of mode %s to 4096 visible characters",
    (mode) => {
      expect(lengthProblem(mode, 4096)).toBeNull();
      expect(lengthProblem(mode, 4097)).toBe("Текст не длиннее 4096 символов");
    },
  );

  it("MAIL-8 ignores the text when only files are sent", () => {
    expect(lengthProblem("files", 9000)).toBeNull();
  });
});

describe("isChatTaken", () => {
  it("MAIL-10 matches the same chat and topic only", () => {
    expect(isChatTaken([chat], "-1001", 3)).toBe(true);
    expect(isChatTaken([chat], "-1001", 4)).toBe(false);
    expect(isChatTaken([chat], "-1002", null)).toBe(false);
    expect(isChatTaken([{ ...chat, topic_id: null }], "-1001", null)).toBe(
      true,
    );
  });
});

describe("filterDialogs", () => {
  const dialogs: TelegramDialog[] = [
    { peer_id: "1", title: "PHP Jobs", type: "channel", username: "phpjobs" },
    { peer_id: "2", title: "Вакансии IT", type: "group", username: null },
    { peer_id: "3", title: "Go", type: "forum", username: "golang_work" },
  ];

  it("MAIL-9 keeps Telegram's order on an empty query", () => {
    expect(filterDialogs(dialogs, "  ").map((d) => d.peer_id)).toEqual([
      "1",
      "2",
      "3",
    ]);
  });

  it("MAIL-9 searches titles and usernames ignoring case", () => {
    expect(filterDialogs(dialogs, "вакан").map((d) => d.peer_id)).toEqual([
      "2",
    ]);
    expect(filterDialogs(dialogs, "WORK").map((d) => d.peer_id)).toEqual(["3"]);
    expect(filterDialogs(dialogs, "@phpjobs").map((d) => d.peer_id)).toEqual([
      "1",
    ]);
  });
});

describe("splitMailings", () => {
  it("MAIL-27 puts archived mailings apart and keeps the order", () => {
    const item = (id: number, status: MailingListItem["status"]) => ({
      id,
      name: `m${id}`,
      status,
      chats_count: 1,
      next_send_at: null,
      last_sent_at: null,
      can_delete: true,
      created_at: "2026-11-26T10:00:00Z",
    });
    const { current, archived } = splitMailings([
      item(4, "active"),
      item(3, "archived"),
      item(2, "finished"),
      item(1, "archived"),
    ]);
    expect(current.map((m) => m.id)).toEqual([4, 2]);
    expect(archived.map((m) => m.id)).toEqual([3, 1]);
  });
});

function mailing(patch: Partial<Mailing>): Mailing {
  return {
    id: 1,
    name: "Backend",
    status: "active",
    format: "plain",
    send_mode: "text",
    text: "Hello",
    files: [],
    schedule: weekdays,
    chats: [
      {
        ...chat,
        id: 7,
        paused_reason: null,
        consecutive_errors: 0,
        last_sent_at: null,
        next_send_at: null,
      },
    ],
    next_send_at: null,
    last_sent_at: null,
    can_delete: true,
    created_at: "2026-11-26T10:00:00Z",
    updated_at: "2026-11-26T10:00:00Z",
    ...patch,
  };
}
