import { useState } from "react";
import {
  autoTitle,
  changeFieldsType,
  DEFAULT_INTERVIEW_MINUTES,
  remindersForType,
  toActionInput,
} from "@/lib/actionDraft";
import type {
  ActionDetails,
  ActionInput,
  ActionType,
  CustomField,
  Dictionaries,
  Settings,
} from "@/lib/types";
import { useRecordForm, type RecordForm } from "./useRecordForm";

type Binding = {
  applicationId: number | null;
  companyId: number | null;
  companyName: string | null;
};

/**
 * Draft of the action form over the record `initial` was made from.
 * `companyNameOf` gives a company name by id, for the prefilled title.
 */
export function useActionForm(
  initial: ActionInput,
  {
    settings,
    dictionaries,
  }: { settings: Settings; dictionaries: Dictionaries },
  isNew: boolean,
  companyNameOf: (id: number | null) => string | null,
) {
  const form = useRecordForm(initial, toActionInput);
  const { draft, set } = form;
  /** ids of the custom fields the user attached */
  const [attached, setAttached] = useState<string[]>([]);
  /** the title follows the type and company until the user edits it */
  const isTitleAuto =
    draft.title.trim() ===
    autoTitle(draft.type, companyNameOf(draft.company_id));

  const setDetail = <K extends keyof ActionDetails>(
    key: K,
    value: ActionDetails[K],
  ) => set("details", { ...draft.details, [key]: value });

  const attachField = (field: CustomField) => {
    setAttached((ids) => [...ids, String(field.id)]);
    form.attachField(field);
  };

  const changeType = (type: ActionType) => {
    set("type", type);
    set(
      "field_values",
      changeFieldsType(draft.field_values, dictionaries, {
        from: draft.type,
        to: type,
        kept: isNew
          ? attached
          : [...Object.keys(initial.field_values), ...attached],
      }),
    );
    // they were about the fields of the old type
    form.clearErrors();
    if (isTitleAuto)
      set("title", autoTitle(type, companyNameOf(draft.company_id)));
    if (isNew) {
      set(
        "reminders",
        remindersForType(draft.reminders, settings, draft.type, type),
      );
    }
    if (type === "interview" && draft.duration_minutes === null) {
      set("duration_minutes", DEFAULT_INTERVIEW_MINUTES);
    }
  };

  const changeBinding = (binding: Binding) => {
    set("application_id", binding.applicationId);
    set("company_id", binding.companyId);
    if (binding.companyId !== draft.company_id) set("contact_ids", []);
    if (isTitleAuto) set("title", autoTitle(draft.type, binding.companyName));
  };

  return { ...form, attachField, setDetail, changeType, changeBinding };
}

export type ActionForm = ReturnType<typeof useActionForm>;
export type ActionRecordForm = RecordForm<ActionInput>;
