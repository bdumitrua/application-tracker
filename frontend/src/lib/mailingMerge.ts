import {
  normalizeChat,
  normalizeDraft,
  type MailingDraft,
} from "./mailingDraft";
import type { MailingChatInput } from "./types";

const isSame = (a: unknown, b: unknown) =>
  JSON.stringify(a) === JSON.stringify(b);

/**
 * `stored` with the fields of `draft` the user changed since `base`. A change
 * that would not be sent (a space being typed) stays until the server's value
 * differs. The keys keep the order of `stored`: forms are compared as JSON.
 */
function mergeFields<T extends object>(
  draft: T,
  base: T,
  stored: T,
  normalize: (value: T) => T,
): T {
  const [now, before, next] = [draft, base, stored].map(normalize) as [T, T, T];
  const merged = { ...stored };
  for (const key of Object.keys(stored) as (keyof T)[]) {
    const isUntouched =
      isSame(draft[key], base[key]) ||
      (isSame(now[key], before[key]) && !isSame(next[key], before[key]));
    if (!isUntouched) merged[key] = draft[key];
  }
  return merged;
}

const isSamePlace = (a: MailingChatInput, b: MailingChatInput) =>
  a.peer_id === b.peer_id && a.topic_id === b.topic_id;

/** A chat and a topic are in a mailing once, so they tell a chat without an id */
const isSameChat = (a: MailingChatInput, b: MailingChatInput) =>
  a.id !== undefined || b.id !== undefined ? a.id === b.id : isSamePlace(a, b);

/** The stored chats in the order of the ones in `base`: new chats are created in that order */
function answersOf(
  base: MailingChatInput[],
  stored: MailingChatInput[],
): (MailingChatInput | undefined)[] {
  const created = stored.filter(
    (chat) => !base.some((entry) => entry.id === chat.id),
  );
  return base.map((chat) =>
    chat.id === undefined
      ? created.shift()
      : stored.find((entry) => entry.id === chat.id),
  );
}

/** Saved chats in the order of the server, the ones not saved yet after them */
function inStoredOrder(
  chats: MailingChatInput[],
  stored: MailingChatInput[],
): MailingChatInput[] {
  const position = ({ id }: MailingChatInput) =>
    id === undefined
      ? stored.length
      : stored.findIndex((entry) => entry.id === id);
  return [...chats].sort((a, b) => position(a) - position(b));
}

function mergeChats(
  draft: MailingChatInput[],
  base: MailingChatInput[],
  stored: MailingChatInput[],
): MailingChatInput[] {
  const answers = answersOf(base, stored);
  const addedElsewhere = stored.filter((chat) => !answers.includes(chat));

  const mergeChat = (chat: MailingChatInput): MailingChatInput[] => {
    const index = base.findIndex((entry) => isSameChat(entry, chat));
    const before = base[index];
    const twin = addedElsewhere.find((entry) => isSamePlace(entry, chat));
    if (!before) {
      if (!twin) return [chat];
      // added here too: what was set in the new row since counts as changed
      const added = {
        ...chat,
        own_schedule: null,
        delete_previous: false,
        paused: false,
      };
      return [mergeFields(chat, added, twin, normalizeChat)];
    }
    const answer = answers[index];
    if (answer) return [mergeFields(chat, before, answer, normalizeChat)];
    // removed elsewhere and added there again
    if (twin) return [mergeFields(chat, before, twin, normalizeChat)];
    // removed elsewhere: only a chat changed here stays, to be added anew
    return isSame(normalizeChat(chat), normalizeChat(before))
      ? []
      : [{ ...chat, id: undefined }];
  };

  const merged = draft.flatMap(mergeChat);
  const missing = addedElsewhere.filter(
    (chat) => !merged.some((entry) => entry.id === chat.id),
  );
  return inStoredOrder([...merged, ...missing], stored);
}

/**
 * The draft of the card once the server has another mailing (MAIL-23, MAIL-38):
 * what the user changed since `base` stays, the rest is as the server stores
 * it. After a save `base` is the draft as it was sent.
 */
export function mergeMailing(
  draft: MailingDraft,
  base: MailingDraft,
  stored: MailingDraft,
): MailingDraft {
  return {
    ...mergeFields(draft, base, stored, normalizeDraft),
    chats: mergeChats(draft.chats, base.chats, stored.chats),
  };
}
