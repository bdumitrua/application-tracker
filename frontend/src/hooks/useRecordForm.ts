import { useState } from "react";
import { ApiError } from "@/lib/api";
import { emptyValue } from "@/lib/applicationDraft";
import type { CustomField, FieldValue, FieldValues } from "@/lib/types";

type WithFields = { field_values: FieldValues };

/**
 * Draft of an application or company form; `initial` is read once (remount
 * to reset). `normalize` turns the draft into the request body.
 */
export function useRecordForm<T extends WithFields>(
  initial: T,
  normalize: (draft: T) => T,
) {
  const [draft, setDraft] = useState(initial);
  const [saved, setSaved] = useState(JSON.stringify(normalize(initial)));
  const [errors, setErrors] = useState<Record<string, string>>({});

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
  const showErrors = (error: unknown) => {
    if (!(error instanceof ApiError)) return setErrors({});
    const next: Record<string, string> = {};
    for (const [key, messages] of Object.entries(error.fieldErrors)) {
      if (messages[0]) next[key] = messages[0];
    }
    setErrors(next);
  };

  const input = normalize(draft);
  return {
    draft,
    input,
    errors,
    isDirty: JSON.stringify(input) !== saved,
    set,
    setFieldValue,
    attachField,
    detachField,
    showErrors,
    clearErrors: () => setErrors({}),
    /** `withIds` gives new rows the ids the server returned (`adoptSavedIds`) */
    markSaved: (savedInput: T, withIds?: (value: T) => T) => {
      if (withIds) setDraft((current) => withIds(current));
      setSaved(JSON.stringify(withIds ? withIds(savedInput) : savedInput));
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
