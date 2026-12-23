// Whether leaving a page with unsaved changes needs a confirmation

type Place = { pathname: string; search: string; state?: unknown };

export type Leaving = {
  currentLocation: Place;
  nextLocation: Place;
  /** "PUSH", "REPLACE", or "POP" for Back and Forward */
  historyAction: string;
};

/** Navigation options of the app's own move after a save or a delete: nothing is left to lose */
export const AFTER_SAVE = { state: { isAfterSave: true } };

function isAfterSave(state: unknown): boolean {
  return typeof state === "object" && state !== null && "isAfterSave" in state;
}

export function mustAskToLeave(
  isDirty: boolean,
  { currentLocation, nextLocation, historyAction }: Leaving,
): boolean {
  if (!isDirty) return false;
  // the mark stays in the history entry, so Back to it is not such a move
  if (historyAction !== "POP" && isAfterSave(nextLocation.state)) return false;
  return (
    currentLocation.pathname !== nextLocation.pathname ||
    currentLocation.search !== nextLocation.search
  );
}
