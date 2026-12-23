import type { MailingDraft } from "./mailingDraft";
import type { MailingChat, MailingChatInput } from "./types";

const isSame = (a: unknown, b: unknown) =>
  JSON.stringify(a) === JSON.stringify(b);

/** `latest` with the values of `stored` where nothing changed since `sent` */
function takeStored<T extends object>(
  keys: (keyof T)[],
  latest: T,
  sent: T,
  stored: T,
): T {
  const merged = { ...latest };
  for (const key of keys) {
    if (isSame(latest[key], sent[key])) merged[key] = stored[key];
  }
  return merged;
}

/** A chat and a topic are in a mailing once, so they tell a chat without an id */
const isSameChat = (a: MailingChatInput, b: MailingChatInput) =>
  a.id !== undefined || b.id !== undefined
    ? a.id === b.id
    : a.peer_id === b.peer_id && a.topic_id === b.topic_id;

/** The chats of the answer in the order of the sent ones: new chats are created in that order */
function answersOf(
  sent: MailingChatInput[],
  stored: MailingChatInput[],
): (MailingChatInput | undefined)[] {
  const created = stored.filter(
    (chat) => !sent.some((entry) => entry.id === chat.id),
  );
  return sent.map((chat) =>
    chat.id === undefined
      ? created.shift()
      : stored.find((entry) => entry.id === chat.id),
  );
}

/**
 * The draft after a save: `sent` is the draft as it was sent, `stored` the one
 * of the answer. What the user changed meanwhile stays, the rest is as the
 * server stores it.
 */
export function mergeSaved(
  latest: MailingDraft,
  sent: MailingDraft,
  stored: MailingDraft,
): MailingDraft {
  const answers = answersOf(sent.chats, stored.chats);
  const chats = latest.chats.map((chat) => {
    const index = sent.chats.findIndex((entry) => isSameChat(entry, chat));
    const before = sent.chats[index];
    const answer = answers[index];
    if (!before || !answer) return chat;
    return takeStored(
      Object.keys(answer) as (keyof MailingChatInput)[],
      chat,
      before,
      answer,
    );
  });
  return {
    ...takeStored(
      ["name", "format", "send_mode", "text", "files", "schedule"],
      latest,
      sent,
      stored,
    ),
    chats,
  };
}

/**
 * The server pauses a chat after errors while the card is open: a pause the
 * user did not change since `base` follows it (MAIL-23).
 */
export function followPauses(
  draft: MailingDraft,
  base: MailingDraft,
  server: Pick<MailingChat, "id" | "paused">[],
): MailingDraft {
  return {
    ...draft,
    chats: draft.chats.map((chat) => {
      if (chat.id === undefined) return chat;
      const before = base.chats.find((entry) => entry.id === chat.id);
      const now = server.find((entry) => entry.id === chat.id);
      return now && before?.paused === chat.paused
        ? { ...chat, paused: now.paused }
        : chat;
    }),
  };
}
