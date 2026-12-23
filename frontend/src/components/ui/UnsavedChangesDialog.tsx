import { useBlocker } from "react-router";
import { useUnsavedMark } from "@/hooks/useUnsavedMark";
import { mustAskToLeave } from "@/lib/leaveGuard";
import { hasUnsavedChanges } from "@/lib/unsavedChanges";
import { ConfirmDialog } from "./ConfirmDialog";

type Props = { isDirty: boolean };

/**
 * Asks before a link, the Back button, or closing the tab drops unsaved
 * changes: of this form and of any other on the page (`useUnsavedMark`), since
 * the router takes one blocker at a time.
 */
export function UnsavedChangesDialog({ isDirty }: Props) {
  useUnsavedMark(isDirty);
  const blocker = useBlocker((leaving) =>
    mustAskToLeave(isDirty || hasUnsavedChanges(), leaving),
  );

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
