import { useState } from "react";
import { ApiError } from "@/lib/api";
import { emptyValue } from "@/lib/applicationDraft";
import { mergeFresh, type WithFields } from "@/lib/mergeFresh";
import type { CustomField, FieldValue } from "@/lib/types";

/**
 * Draft of a record's form. `initial` is the form of the record as the server
 * has it now: when it changes, the fields not touched here follow it and the
 * edits stay. `normalize` turns the draft into the request body.
 */
export function useRecordForm<T extends WithFields>(
  initial: T,
  normalize: (draft: T) => T,
) {
  const [draft, setDraft] = useState(initial);
  /** what the draft is compared with, normalized */
  const [base, setBase] = useState(() => normalize(initial));
  const [errors, setErrors] = useState<Record<string, string>>({});
  const incoming = JSON.stringify(normalize(initial));
  const [seen, setSeen] = useState(incoming);

  if (incoming !== seen) {
    setSeen(incoming);
    setDraft(mergeFresh(draft, base, initial, normalize));
    setBase(normalize(initial));
  }

  const set = <K extends keyof T>(key: K, value: T[K]) =>
    setDraft((current) => ({ ...current, [key]: value }));

  const setFieldValue = (fieldId: number, value: FieldValue) =>
    setDraft((current) => ({
      ...current,
      field_values: { ...current.field_values, [fieldId]: value },
    }));

  const attachField = (field: CustomField) =>
    setFieldValue(field.id, emptyValue(field.type));

  const detachField = (fieldId: number) =>
    setDraft((current) => {
      const field_values = { ...current.field_values };
      delete field_values[fieldId];
      return { ...current, field_values };
    });

  /** API errors are keyed like "field_values.4": keep the first message */
  const showErrors = (
    error: unknown,
    pathInForm: (path: string) => string = (path) => path,
  ) => {
    if (!(error instanceof ApiError)) return setErrors({});
    const next: Record<string, string> = {};
    for (const [key, messages] of Object.entries(error.fieldErrors)) {
      if (messages[0]) next[pathInForm(key)] = messages[0];
    }
    setErrors(next);
  };

  const input = normalize(draft);
  return {
    draft,
    input,
    errors,
    isDirty: JSON.stringify(input) !== JSON.stringify(base),
    set,
    setFieldValue,
    attachField,
    detachField,
    showErrors,
    clearErrors: () => setErrors({}),
    /**
     * After a save: `sent` is its input, `stored` the form of the record it
     * returned. Edits made meanwhile stay. `withIds` gives new rows the ids
     * the server returned (`adoptSavedIds`).
     */
    markSaved: (
      sent: T,
      stored: T,
      withIds: (value: T) => T = (value) => value,
    ) => {
      setDraft((latest) =>
        mergeFresh(withIds(latest), withIds(sent), stored, normalize),
      );
      setBase(normalize(stored));
      setErrors({});
    },
  };
}

export type RecordForm<T extends WithFields> = ReturnType<
  typeof useRecordForm<T>
>;

/** The part of a form the custom fields section works with */
export type FieldValuesForm = Pick<
  RecordForm<WithFields>,
  "draft" | "errors" | "setFieldValue" | "attachField" | "detachField"
>;
