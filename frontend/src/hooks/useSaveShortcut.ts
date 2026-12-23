import { useEffect } from "react";

/** The id of the save button that Cmd/Ctrl+S presses */
export const SAVE_BUTTON_ID = "save-record";

/** Cmd/Ctrl+S saves */
export function useSaveShortcut() {
  useEffect(() => {
    const onKeyDown = (event: KeyboardEvent) => {
      if (event.key === "s" && (event.metaKey || event.ctrlKey)) {
        event.preventDefault();
        // a number field shows what it stores once it is left: the save must match the screen
        const field = document.activeElement;
        if (field instanceof HTMLInputElement && field.type === "number") {
          field.blur();
          field.focus();
        }
        document.getElementById(SAVE_BUTTON_ID)?.click();
      }
    };
    window.addEventListener("keydown", onKeyDown);
    return () => window.removeEventListener("keydown", onKeyDown);
  }, []);
}
