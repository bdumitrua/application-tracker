import { useBlocker } from "react-router";
import { mustAskToLeave } from "@/lib/leaveGuard";
import { ConfirmDialog } from "./ConfirmDialog";

type Props = { isDirty: boolean };

/** Asks before a link or the Back button drops unsaved changes */
export function UnsavedChangesDialog({ isDirty }: Props) {
  const blocker = useBlocker((leaving) => mustAskToLeave(isDirty, leaving));
  return (
    <ConfirmDialog
      isOpen={blocker.state === "blocked"}
      onOpenChange={(isOpen) => !isOpen && blocker.reset?.()}
      title="Уйти без сохранения?"
      description="Несохранённые изменения пропадут."
      confirmLabel="Уйти"
      onConfirm={() => blocker.proceed?.()}
    />
  );
}
