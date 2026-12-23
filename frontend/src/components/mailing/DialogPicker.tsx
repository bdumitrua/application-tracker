import { ChevronRight } from "lucide-react";
import { useState } from "react";
import { errorMessage } from "@/lib/api";
import { blockingError } from "@/lib/loadState";
import { filterDialogs, isChatTaken } from "@/lib/mailingDraft";
import { useTelegramDialogs } from "@/lib/mailingQueries";
import type { MailingChatInput, TelegramDialog } from "@/lib/types";
import { Button } from "../ui/Button";
import { Dialog } from "../ui/Dialog";
import { StateMessage } from "../ui/StateMessage";
import { SearchInput } from "../filters/SearchInput";
import { TopicList } from "./TopicList";

type Props = {
  isOpen: boolean;
  onOpenChange: (isOpen: boolean) => void;
  /** chats already in the mailing (MAIL-10) */
  chats: MailingChatInput[];
  onPick: (chat: MailingChatInput) => void;
};

/** A new chat row for a dialog, and a topic of a forum */
function chatOf(
  dialog: TelegramDialog,
  topic: { id: number; title: string } | null,
): MailingChatInput {
  return {
    peer_id: dialog.peer_id,
    title: dialog.title,
    type: dialog.type,
    username: dialog.username,
    topic_id: topic?.id ?? null,
    topic_title: topic?.title ?? null,
    own_schedule: null,
    delete_previous: false,
    paused: false,
  };
}

/** MAIL-9: the account's chats where it may post, searchable; a forum asks for a topic */
export function DialogPicker({ isOpen, onOpenChange, chats, onPick }: Props) {
  const [query, setQuery] = useState("");
  const [forum, setForum] = useState<TelegramDialog | null>(null);
  const dialogs = useTelegramDialogs(isOpen);
  const error = blockingError(dialogs);

  const handleOpenChange = (next: boolean) => {
    if (!next) {
      setQuery("");
      setForum(null);
    }
    onOpenChange(next);
  };

  const handlePick = (dialog: TelegramDialog) => {
    if (dialog.type === "forum") return setForum(dialog);
    onPick(chatOf(dialog, null));
    handleOpenChange(false);
  };

  return (
    <Dialog
      isOpen={isOpen}
      onOpenChange={handleOpenChange}
      title={forum ? `Тема в «${forum.title}»` : "Добавить чат"}
    >
      {forum ? (
        <TopicList
          peerId={forum.peer_id}
          isTaken={(topicId) => isChatTaken(chats, forum.peer_id, topicId)}
          onBack={() => setForum(null)}
          onPick={(topic) => {
            onPick(chatOf(forum, topic));
            handleOpenChange(false);
          }}
        />
      ) : error ? (
        <StateMessage
          kind="error"
          text={errorMessage(error)}
          onRetry={() => void dialogs.refetch()}
        />
      ) : !dialogs.data ? (
        <StateMessage kind="loading" />
      ) : (
        <div className="flex flex-col gap-3">
          <SearchInput
            value={query}
            onChange={setQuery}
            placeholder="Название или @username"
          />
          <ul className="flex max-h-[60dvh] flex-col gap-1 overflow-y-auto">
            {filterDialogs(dialogs.data, query).map((dialog) => {
              const isTaken =
                dialog.type !== "forum" &&
                isChatTaken(chats, dialog.peer_id, null);
              return (
                <li key={dialog.peer_id}>
                  <Button
                    variant="ghost"
                    disabled={isTaken}
                    onClick={() => handlePick(dialog)}
                    className="h-auto w-full justify-between py-2 text-left"
                  >
                    <span className="min-w-0">
                      <span className="block truncate text-fg">
                        {dialog.title}
                      </span>
                      <span className="block text-xs font-normal text-fg-subtle">
                        {isTaken
                          ? "Чат уже есть в рассылке"
                          : dialog.username
                            ? `@${dialog.username}`
                            : null}
                      </span>
                    </span>
                    {dialog.type === "forum" ? <ChevronRight /> : null}
                  </Button>
                </li>
              );
            })}
          </ul>
        </div>
      )}
    </Dialog>
  );
}
