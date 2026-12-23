import {
  Archive,
  ArchiveRestore,
  Bookmark,
  Pause,
  Play,
  Send,
  Trash2,
} from "lucide-react";
import { useNavigate } from "react-router";
import { useState } from "react";
import { errorMessage } from "@/lib/api";
import { pluralize } from "@/lib/format";
import { AFTER_SAVE } from "@/lib/leaveGuard";
import { useMailingMutations } from "@/lib/mailingQueries";
import { toast } from "@/lib/toast";
import type { Mailing } from "@/lib/types";
import { ConfirmDialog } from "../ui/ConfirmDialog";
import { IconAction } from "./IconAction";

type Props = { mailing: Mailing; isDirty: boolean };

const SAVE_FIRST = "Сначала сохраните изменения";

/** Send now or to oneself, pause, archive, delete (MAIL-17 … MAIL-20, MAIL-26, MAIL-27) */
export function MailingActions({ mailing, isDirty }: Props) {
  const navigate = useNavigate();
  const { pause, archive, remove, sendNow, sendSelf } = useMailingMutations(
    mailing.id,
  );
  const [confirming, setConfirming] = useState<"send" | "delete" | null>(null);
  const onError = (error: unknown) => toast.error(errorMessage(error));
  const isArchived = mailing.status === "archived";
  const canPause = mailing.status === "active" || mailing.status === "paused";

  const handleSendNow = () =>
    sendNow.mutate(undefined, {
      onSettled: () => setConfirming(null),
      onSuccess: ({ queued }) => {
        toast.success(
          `В очереди: ${queued} ${pluralize(queued, "чат", "чата", "чатов")}`,
        );
      },
      onError,
    });

  const handleDelete = () =>
    remove.mutate(undefined, {
      onSuccess: () => {
        toast.success("Рассылка удалена");
        navigate("/mailings", AFTER_SAVE);
      },
      onError,
    });

  return (
    <>
      {isArchived ? null : (
        <>
          <IconAction
            label={isDirty ? SAVE_FIRST : "Отправить себе в «Избранное»"}
            icon={Bookmark}
            isPending={sendSelf.isPending}
            disabled={isDirty}
            onClick={() =>
              sendSelf.mutate(undefined, {
                onSuccess: () => toast.success("Отправлено в «Избранное»"),
                onError,
              })
            }
          />
          <IconAction
            label={isDirty ? SAVE_FIRST : "Отправить сейчас"}
            icon={Send}
            isPending={sendNow.isPending}
            disabled={isDirty}
            onClick={() => setConfirming("send")}
          />
        </>
      )}
      {canPause ? (
        <IconAction
          label={mailing.status === "paused" ? "Возобновить" : "Пауза"}
          icon={mailing.status === "paused" ? Play : Pause}
          isPending={pause.isPending}
          onClick={() => pause.mutate(mailing.status !== "paused", { onError })}
        />
      ) : null}
      <IconAction
        label={isArchived ? "Вернуть из архива" : "В архив"}
        icon={isArchived ? ArchiveRestore : Archive}
        isPending={archive.isPending}
        onClick={() =>
          archive.mutate(!isArchived, {
            onSuccess: () =>
              toast.success(
                isArchived
                  ? "Рассылка возвращена на паузе"
                  : "Рассылка в архиве",
              ),
            onError,
          })
        }
      />
      {mailing.can_delete ? (
        <IconAction
          label="Удалить"
          icon={Trash2}
          onClick={() => setConfirming("delete")}
        />
      ) : null}
      <ConfirmDialog
        isOpen={confirming === "send"}
        onOpenChange={(isOpen) => setConfirming(isOpen ? "send" : null)}
        title="Отправить сейчас?"
        description="Пост уйдёт во все чаты рассылки, кроме тех, что на паузе. Расписание не сдвинется."
        confirmLabel="Отправить"
        isPending={sendNow.isPending}
        onConfirm={handleSendNow}
      />
      <ConfirmDialog
        isOpen={confirming === "delete"}
        onOpenChange={(isOpen) => setConfirming(isOpen ? "delete" : null)}
        title={`Удалить «${mailing.name}»?`}
        description="Удалить рассылку вместе с её файлами?"
        isPending={remove.isPending}
        onConfirm={handleDelete}
      />
    </>
  );
}
