import { Checkbox } from "radix-ui";
import { Check } from "lucide-react";
import { parseNumber } from "@/lib/applicationDraft";
import type { CustomField, FieldValue } from "@/lib/types";
import { Chip } from "../ui/Chip";
import { Input } from "../ui/Input";
import { OptionPicker } from "../ui/OptionPicker";
import { Textarea } from "../ui/Textarea";

type Props = {
  field: CustomField;
  value: FieldValue;
  onChange: (value: FieldValue) => void;
  isInvalid: boolean;
};

/** The input for one custom field, by its type */
export function FieldValueInput({ field, value, onChange, isInvalid }: Props) {
  const text =
    typeof value === "string" || typeof value === "number" ? String(value) : "";
  const options = field.options.map((o) => ({ id: o.id, label: o.label }));

  switch (field.type) {
    case "text":
      return (
        <Textarea
          value={text}
          onChange={(e) => onChange(e.target.value)}
          aria-invalid={isInvalid}
        />
      );
    case "number":
      return (
        <Input
          type="number"
          value={text}
          onChange={(e) => onChange(parseNumber(e.target.value))}
          aria-invalid={isInvalid}
        />
      );
    case "date":
      return (
        <Input
          type="date"
          value={text}
          onChange={(e) => onChange(e.target.value)}
          aria-invalid={isInvalid}
        />
      );
    case "url":
      return (
        <Input
          type="url"
          placeholder="https://"
          value={text}
          onChange={(e) => onChange(e.target.value)}
          aria-invalid={isInvalid}
        />
      );
    case "checkbox":
      return (
        <label className="flex h-9 cursor-pointer items-center gap-2.5 text-sm">
          <Checkbox.Root
            checked={value === true}
            onCheckedChange={(checked) => onChange(checked === true)}
            className="flex size-5 items-center justify-center rounded-md border border-border-strong bg-surface-2 data-[state=checked]:border-accent data-[state=checked]:bg-accent"
          >
            <Checkbox.Indicator>
              <Check className="size-3.5 text-accent-fg" />
            </Checkbox.Indicator>
          </Checkbox.Root>
          {value === true ? "Да" : "Нет"}
        </label>
      );
    case "radio":
      return (
        <div className="flex flex-wrap gap-1.5">
          {field.options.map((option) => (
            <Chip
              key={option.id}
              isActive={value === option.id}
              onClick={() => onChange(value === option.id ? null : option.id)}
            >
              {option.label}
            </Chip>
          ))}
        </div>
      );
    case "select":
      return (
        <OptionPicker
          options={options}
          value={typeof value === "number" ? [value] : []}
          onChange={(ids) => onChange(ids[0] ?? null)}
          isMultiple={false}
        />
      );
    case "multiselect":
      return (
        <OptionPicker
          options={options}
          value={Array.isArray(value) ? value : []}
          onChange={onChange}
          isMultiple
        />
      );
    default:
      return (
        <Input
          value={text}
          onChange={(e) => onChange(e.target.value)}
          aria-invalid={isInvalid}
        />
      );
  }
}
