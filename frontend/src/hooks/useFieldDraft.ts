import { useState } from "react";
import type {
  ActionType,
  CustomField,
  CustomFieldInput,
  FieldScope,
  FieldType,
} from "@/lib/types";

export type OptionDraft = {
  key: string;
  id?: number;
  label: string;
  usage_count: number;
};

export const CHOICE_TYPES: FieldType[] = ["radio", "select", "multiselect"];

let nextKey = 1;
const newKey = () => `new-${nextKey++}`;

/** Edit state of one custom field and its options; `field` is null when creating a field of `scope` */
export function useFieldDraft(field: CustomField | null, scope: FieldScope) {
  const [name, setName] = useState(field?.name ?? "");
  const [type, setType] = useState<FieldType>(field?.type ?? "string");
  const [isDefault, setIsDefault] = useState(field?.is_default ?? false);
  const [actionTypes, setActionTypes] = useState<ActionType[]>(
    field?.action_types ?? [],
  );
  const fieldScope = field?.scope ?? scope;
  const [options, setOptions] = useState<OptionDraft[]>(
    field?.options.map((o) => ({
      key: `id-${o.id}`,
      id: o.id,
      label: o.label,
      usage_count: o.usage_count,
    })) ?? [],
  );
  const isChoice = CHOICE_TYPES.includes(type);

  const updateOption = (key: string, label: string) =>
    setOptions((list) =>
      list.map((o) => (o.key === key ? { ...o, label } : o)),
    );
  const addOption = () =>
    setOptions((list) => [
      ...list,
      { key: newKey(), label: "", usage_count: 0 },
    ]);
  const removeOption = (key: string) =>
    setOptions((list) => list.filter((o) => o.key !== key));
  const moveOption = (key: string, step: -1 | 1) =>
    setOptions((list) => {
      const from = list.findIndex((o) => o.key === key);
      const to = from + step;
      if (from < 0 || to < 0 || to >= list.length) return list;
      const next = [...list];
      next.splice(to, 0, ...next.splice(from, 1));
      return next;
    });

  const filledOptions = options.filter((o) => o.label.trim() !== "");
  const input: CustomFieldInput = {
    name: name.trim(),
    type,
    scope: fieldScope,
    is_default: isDefault,
    ...(fieldScope === "action" ? { action_types: actionTypes } : {}),
    options: isChoice
      ? filledOptions.map((o) => ({ id: o.id, label: o.label.trim() }))
      : [],
  };
  /** options with values that saving would remove: shown before saving */
  const removedUsage =
    field?.options
      .filter(
        (o) => o.usage_count > 0 && !filledOptions.some((d) => d.id === o.id),
      )
      .reduce((sum, o) => sum + o.usage_count, 0) ?? 0;

  return {
    name,
    setName,
    type,
    setType,
    isDefault,
    setIsDefault,
    actionTypes,
    setActionTypes,
    options,
    isChoice,
    updateOption,
    addOption,
    removeOption,
    moveOption,
    input,
    removedUsage,
    isValid: input.name !== "" && (!isChoice || input.options.length > 0),
  };
}

export type FieldDraft = ReturnType<typeof useFieldDraft>;
