import { useMailingActions } from "@/hooks/useMailingActions";
import type { Mailing } from "@/lib/types";
import { ConfirmDialog } from "../ui/ConfirmDialog";
import { HeaderActionsMenu } from "./HeaderActionsMenu";
import { IconAction } from "./IconAction";

type Props = { mailing: Mailing; isDirty: boolean };

/** The actions of the card header: icons in a row, on a phone one menu */
export function MailingActions({ mailing, isDirty }: Props) {
  const {
    actions,
    confirming,
    setConfirming,
    handleSendNow,
    handleDelete,
    isSending,
    isRemoving,
  } = useMailingActions(mailing, isDirty);

  return (
    <>
      <div className="hidden items-center gap-3 sm:flex">
        {actions.map(({ label, icon, isPending, blockedBy, onClick }) => (
          <IconAction
            key={label}
            label={blockedBy ?? label}
            icon={icon}
            isPending={isPending}
            disabled={blockedBy !== undefined}
            onClick={onClick}
          />
        ))}
      </div>
      <div className="sm:hidden">
        <HeaderActionsMenu actions={actions} />
      </div>
      <ConfirmDialog
        isOpen={confirming === "send"}
        onOpenChange={(isOpen) => setConfirming(isOpen ? "send" : null)}
        title="Отправить сейчас?"
        description="Пост уйдёт во все чаты рассылки, кроме тех, что на паузе. Расписание не сдвинется, но плановая отправка в ближайший час будет пропущена."
        confirmLabel="Отправить"
        isPending={isSending}
        onConfirm={handleSendNow}
      />
      <ConfirmDialog
        isOpen={confirming === "delete"}
        onOpenChange={(isOpen) => setConfirming(isOpen ? "delete" : null)}
        title={`Удалить «${mailing.name}»?`}
        description="Удалить рассылку вместе с её файлами?"
        isPending={isRemoving}
        onConfirm={handleDelete}
      />
    </>
  );
}
