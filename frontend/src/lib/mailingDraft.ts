import { formatDate, pluralize } from "./format";
import { LEADING_AT } from "./regex";
import { WEEKDAYS } from "./recurrence";
import type {
  Mailing,
  MailingChatInput,
  MailingFile,
  MailingFormat,
  MailingInput,
  MailingListItem,
  MailingSendMode,
  Schedule,
  ScheduleType,
  TelegramDialog,
} from "./types";

// Limits mirror the backend (MAIL-3, MAIL-8)
export const MAX_MAILING_FILES = 10;
export const TEXT_LIMIT = 4096;
export const CAPTION_LIMIT = 1024;

/** The card's form: the editable part of a mailing */
export type MailingDraft = {
  name: string;
  format: MailingFormat;
  send_mode: MailingSendMode;
  text: string;
  files: MailingFile[];
  schedule: Schedule;
  chats: MailingChatInput[];
};

export function defaultSchedule(today: string): Schedule {
  return {
    type: "interval",
    every_days: 3,
    start_date: today,
    weekdays: [],
    date: null,
    time: "10:00",
  };
}

export function emptyDraft(today: string): MailingDraft {
  return {
    name: "",
    format: "plain",
    send_mode: "text",
    text: "",
    files: [],
    schedule: defaultSchedule(today),
    chats: [],
  };
}

export function draftFromMailing(mailing: Mailing): MailingDraft {
  return {
    name: mailing.name,
    format: mailing.format,
    send_mode: mailing.send_mode,
    text: mailing.text,
    files: mailing.files,
    schedule: mailing.schedule,
    chats: mailing.chats.map((chat) => ({
      id: chat.id,
      peer_id: chat.peer_id,
      title: chat.title,
      type: chat.type,
      username: chat.username,
      topic_id: chat.topic_id,
      topic_title: chat.topic_title,
      own_schedule: chat.own_schedule,
      delete_previous: chat.delete_previous,
      paused: chat.paused,
    })),
  };
}

/** Only the fields of the schedule's own type; the rest as the server stores them */
function normalizeSchedule(schedule: Schedule): Schedule {
  const { type } = schedule;
  return {
    type,
    every_days: type === "interval" ? schedule.every_days : null,
    start_date: type === "interval" ? schedule.start_date : null,
    weekdays:
      type === "weekdays" ? [...schedule.weekdays].sort((a, b) => a - b) : [],
    date: type === "once" ? schedule.date : null,
    time: schedule.time,
  };
}

export function normalizeChat(chat: MailingChatInput): MailingChatInput {
  return {
    ...chat,
    own_schedule: chat.own_schedule && normalizeSchedule(chat.own_schedule),
  };
}

/** The draft as it is sent. The text goes as typed: whitespace matters in Markdown and code blocks */
export function normalizeDraft(draft: MailingDraft): MailingDraft {
  return {
    ...draft,
    name: draft.name.trim(),
    text: draft.text.trim() === "" ? "" : draft.text,
    schedule: normalizeSchedule(draft.schedule),
    chats: draft.chats.map(normalizeChat),
  };
}

export function inputFromDraft(draft: MailingDraft): MailingInput {
  const { files, ...fields } = normalizeDraft(draft);
  return { ...fields, file_ids: files.map((file) => file.id) };
}

/**
 * The request body: a chat's pause goes only when the user changed it, since
 * the server may have paused the chat after errors while the form was open.
 * `loaded` are the chats as the form got them from the server.
 */
export function omitUnchangedPause(
  input: MailingInput,
  loaded: MailingChatInput[],
): MailingInput {
  return {
    ...input,
    chats: input.chats.map(({ paused, ...chat }) => {
      const before = loaded.find((entry) => entry.id === chat.id);
      return chat.id !== undefined && before?.paused === paused
        ? chat
        : { ...chat, paused };
    }),
  };
}

/** Another schedule type with its fields filled where they were empty */
export function switchScheduleType(
  schedule: Schedule,
  type: ScheduleType,
  today: string,
): Schedule {
  return {
    ...schedule,
    type,
    every_days:
      type === "interval" ? (schedule.every_days ?? 3) : schedule.every_days,
    start_date:
      type === "interval"
        ? (schedule.start_date ?? today)
        : schedule.start_date,
    weekdays:
      type === "weekdays" && schedule.weekdays.length === 0
        ? [1, 2, 3, 4, 5]
        : schedule.weekdays,
    date: type === "once" ? (schedule.date ?? today) : schedule.date,
  };
}

/** "Каждые 3 дня с 1 дек. 2026 г. в 10:00", "По пн, ср в 10:00", "Один раз …" */
export function scheduleSummary(schedule: Schedule): string {
  const at = `в ${schedule.time}`;
  if (schedule.type === "once") {
    return `Один раз ${formatDate(schedule.date) ?? ""} ${at}`;
  }
  if (schedule.type === "weekdays") {
    if (schedule.weekdays.length === WEEKDAYS.length) {
      return `Каждый день ${at}`;
    }
    const days = WEEKDAYS.filter((w) => schedule.weekdays.includes(w.day))
      .map((w) => w.short)
      .join(", ");
    return `По ${days} ${at}`;
  }
  const n = schedule.every_days ?? 1;
  const every =
    n === 1
      ? "Каждый день"
      : `${pluralize(n, "Каждый", "Каждые", "Каждые")} ${n} ${pluralize(n, "день", "дня", "дней")}`;
  return `${every} с ${formatDate(schedule.start_date) ?? ""} ${at}`;
}

/** MAIL-7: what the send mode needs and the mailing lacks */
export function contentProblem(
  mode: MailingSendMode,
  hasText: boolean,
  filesCount: number,
): string | null {
  if (mode !== "files" && !hasText) return "Добавьте текст";
  if (mode !== "text" && filesCount === 0) return "Добавьте файлы";
  return null;
}

/** MAIL-8: Telegram's limits on the visible length of a message or a caption */
export function lengthProblem(
  mode: MailingSendMode,
  visibleLength: number,
): string | null {
  if (mode === "files") return null;
  if (mode === "caption") {
    return visibleLength > CAPTION_LIMIT
      ? `Подпись к файлам не длиннее ${CAPTION_LIMIT} символов, выберите «Текст и файлы отдельно»`
      : null;
  }
  return visibleLength > TEXT_LIMIT
    ? `Текст не длиннее ${TEXT_LIMIT} символов`
    : null;
}

/** MAIL-10: a chat (and topic of a forum) is added to a mailing once */
export function isChatTaken(
  chats: Pick<MailingChatInput, "peer_id" | "topic_id">[],
  peerId: string,
  topicId: number | null,
): boolean {
  return chats.some(
    (chat) => chat.peer_id === peerId && chat.topic_id === topicId,
  );
}

/** MAIL-9: the picker's search over titles and usernames */
export function filterDialogs(
  dialogs: TelegramDialog[],
  query: string,
): TelegramDialog[] {
  const needle = query.trim().replace(LEADING_AT, "").toLowerCase();
  if (needle === "") return dialogs;
  return dialogs.filter(
    (dialog) =>
      dialog.title.toLowerCase().includes(needle) ||
      (dialog.username?.toLowerCase().includes(needle) ?? false),
  );
}

/** MAIL-27: the archive is listed apart, collapsed */
export function splitMailings(list: MailingListItem[]) {
  return {
    current: list.filter((mailing) => mailing.status !== "archived"),
    archived: list.filter((mailing) => mailing.status === "archived"),
  };
}
