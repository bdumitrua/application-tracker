// Which forms on the screen hold unsaved edits, for code outside those forms

const unsavedForms = new Set<symbol>();

export function hasUnsavedChanges(): boolean {
  return unsavedForms.size > 0;
}

/** Marks one form as unsaved; the returned function takes the mark away */
export function markUnsaved(): () => void {
  const form = Symbol("unsaved form");
  unsavedForms.add(form);
  return () => {
    unsavedForms.delete(form);
  };
}

/** After a sign-out the edits have nowhere to go: the leaving page must not ask */
export function forgetUnsavedChanges() {
  unsavedForms.clear();
}
