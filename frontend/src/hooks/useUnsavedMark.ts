import { useEffect } from "react";
import { hasUnsavedChanges, markUnsaved } from "@/lib/unsavedChanges";

/**
 * Counts this form among the unsaved ones: closing the tab, signing out and
 * leaving the page (`UnsavedChangesDialog` of the page) ask first.
 */
export function useUnsavedMark(isDirty: boolean) {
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
}
