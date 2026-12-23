import { useEffect } from "react";

/** The id of the save button that Cmd/Ctrl+S presses */
export const SAVE_BUTTON_ID = "save-record";

/** Cmd/Ctrl+S saves; closing or reloading the tab with unsaved changes asks first */
export function useSaveShortcut(isDirty: boolean) {
  useEffect(() => {
    const onKeyDown = (event: KeyboardEvent) => {
      if (event.key === "s" && (event.metaKey || event.ctrlKey)) {
        event.preventDefault();
        document.getElementById(SAVE_BUTTON_ID)?.click();
      }
    };
    const onBeforeUnload = (event: BeforeUnloadEvent) => {
      if (isDirty) event.preventDefault();
    };
    window.addEventListener("keydown", onKeyDown);
    window.addEventListener("beforeunload", onBeforeUnload);
    return () => {
      window.removeEventListener("keydown", onKeyDown);
      window.removeEventListener("beforeunload", onBeforeUnload);
    };
  }, [isDirty]);
}
