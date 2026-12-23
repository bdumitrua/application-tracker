import {
  Archive,
  ArchiveRestore,
  Bookmark,
  Pause,
  Play,
  Send,
  Trash2,
  type LucideIcon,
} from "lucide-react";
import { useState } from "react";
import { errorMessage } from "@/lib/api";
import { pluralize } from "@/lib/format";
import { AFTER_SAVE } from "@/lib/leaveGuard";
import { useMailingMutations } from "@/lib/mailingQueries";
import { toast } from "@/lib/toast";
import type { Mailing } from "@/lib/types";
import { useNavigateFromPage } from "./useNavigateFromPage";

export type HeaderAction = {
  label: string;
  icon: LucideIcon;
  onClick: () => void;
  isPending?: boolean;
  /** why the action is not available now */
  blockedBy?: string;
};

/** What can be done with a saved mailing (MAIL-17 … MAIL-20, MAIL-26, MAIL-27) */
export function useMailingActions(mailing: Mailing, isDirty: boolean) {
  const navigate = useNavigateFromPage();
  const { pause, archive, remove, sendNow, sendSelf } = useMailingMutations(
    mailing.id,
  );
  const [confirming, setConfirming] = useState<"send" | "delete" | null>(null);
  const onError = (error: unknown) => toast.error(errorMessage(error));
  const isArchived = mailing.status === "archived";
  const isPaused = mailing.status === "paused";
  const blockedBy = isDirty ? "Сначала сохраните изменения" : undefined;

  // the callbacks of mutate() would not run after the card is left
  const handleSendSelf = () =>
    void sendSelf
      .mutateAsync()
      .then(() => toast.success("Отправлено в «Избранное»"), onError);

  const handleSendNow = () =>
    void sendNow
      .mutateAsync()
      .then(
        ({ queued }) =>
          toast.success(
            `В очереди: ${queued} ${pluralize(queued, "чат", "чата", "чатов")}`,
          ),
        onError,
      )
      .finally(() => setConfirming(null));

  const handlePause = () => void pause.mutateAsync(!isPaused).catch(onError);

  const handleArchive = () =>
    void archive
      .mutateAsync(!isArchived)
      .then(
        () =>
          toast.success(
            isArchived ? "Рассылка возвращена на паузе" : "Рассылка в архиве",
          ),
        onError,
      );

  const handleDelete = () =>
    void remove.mutateAsync().then(() => {
      toast.success("Рассылка удалена");
      navigate("/mailings", AFTER_SAVE);
    }, onError);

  const actions: HeaderAction[] = [];
  if (!isArchived)
    actions.push(
      {
        label: "Отправить себе в «Избранное»",
        icon: Bookmark,
        isPending: sendSelf.isPending,
        blockedBy,
        onClick: handleSendSelf,
      },
      {
        label: "Отправить сейчас",
        icon: Send,
        isPending: sendNow.isPending,
        blockedBy,
        onClick: () => setConfirming("send"),
      },
    );
  if (isPaused || mailing.status === "active")
    actions.push({
      label: isPaused ? "Возобновить" : "Пауза",
      icon: isPaused ? Play : Pause,
      isPending: pause.isPending,
      onClick: handlePause,
    });
  actions.push({
    label: isArchived ? "Вернуть из архива" : "В архив",
    icon: isArchived ? ArchiveRestore : Archive,
    isPending: archive.isPending,
    onClick: handleArchive,
  });
  if (mailing.can_delete)
    actions.push({
      label: "Удалить",
      icon: Trash2,
      isPending: remove.isPending,
      onClick: () => setConfirming("delete"),
    });

  return {
    actions,
    confirming,
    setConfirming,
    handleSendNow,
    handleDelete,
    isSending: sendNow.isPending,
    isRemoving: remove.isPending,
  };
}
