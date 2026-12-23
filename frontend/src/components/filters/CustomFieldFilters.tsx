import { toggleValue } from "@/lib/filters";
import type { CustomField } from "@/lib/types";
import { Chip } from "../ui/Chip";
import { FilterGroup } from "./FilterGroup";

type Props = {
  fields: CustomField[];
  value: Record<string, string[]>;
  onChange: (value: Record<string, string[]>) => void;
};

const FILTERABLE = new Set(["checkbox", "radio", "select", "multiselect"]);

const CHECKBOX_CHOICES = [
  { value: "1", label: "Да" },
  { value: "0", label: "Нет" },
];

/** Filters by custom fields that have a fixed set of values */
export function CustomFieldFilters({ fields, value, onChange }: Props) {
  const filterable = fields.filter((field) => FILTERABLE.has(field.type));

  const handleToggle = (fieldId: number, choice: string) => {
    const next = { ...value };
    const values = toggleValue(next[fieldId] ?? [], choice);
    if (values.length > 0) next[fieldId] = values;
    else delete next[fieldId];
    onChange(next);
  };

  return filterable.map((field) => {
    const choices =
      field.type === "checkbox"
        ? CHECKBOX_CHOICES
        : field.options.map((option) => ({
            value: String(option.id),
            label: option.label,
          }));
    if (choices.length === 0) return null;
    return (
      <FilterGroup key={field.id} title={field.name}>
        {choices.map((choice) => (
          <Chip
            key={choice.value}
            isActive={(value[field.id] ?? []).includes(choice.value)}
            onClick={() => handleToggle(field.id, choice.value)}
          >
            {choice.label}
          </Chip>
        ))}
      </FilterGroup>
    );
  });
}
