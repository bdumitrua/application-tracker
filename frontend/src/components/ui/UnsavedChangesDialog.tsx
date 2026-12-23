import { useEffect } from "react";
import { useBlocker } from "react-router";
import { mustAskToLeave } from "@/lib/leaveGuard";
import { hasUnsavedChanges, markUnsaved } from "@/lib/unsavedChanges";
import { ConfirmDialog } from "./ConfirmDialog";

type Props = { isDirty: boolean };

/** Asks before a link, the Back button, or closing the tab drops unsaved changes */
export function UnsavedChangesDialog({ isDirty }: Props) {
  const blocker = useBlocker((leaving) => mustAskToLeave(isDirty, leaving));

  useEffect(() => {
    if (!isDirty) return;
    const unmark = markUnsaved();
    const onBeforeUnload = (event: BeforeUnloadEvent) => {
      if (hasUnsavedChanges()) event.preventDefault();
    };
    window.addEventListener("beforeunload", onBeforeUnload);
    return () => {
      window.removeEventListener("beforeunload", onBeforeUnload);
      unmark();
    };
  }, [isDirty]);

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
