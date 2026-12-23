import { useState, type ComponentProps, type FocusEvent } from "react";
import { parseNumber } from "@/lib/applicationDraft";
import { shownNumber } from "@/lib/numberField";
import { Input } from "./Input";

type Props = Omit<
  ComponentProps<"input">,
  "type" | "value" | "onChange" | "onBlur"
> & {
  value: number | null;
  /** null: cleared, or not a number yet; ignored by a field that always holds one */
  onChange: (value: number | null) => void;
};

/** A number field: the typed text stays as it is until the user leaves the field, then the stored number shows */
export function NumberInput({ value, onChange, ...props }: Props) {
  const [text, setText] = useState<string | null>(null);

  const handleBlur = (event: FocusEvent<HTMLInputElement>) => {
    // the browser keeps showing "1e" or "-", though its value is empty
    if (event.target.validity.badInput) event.target.value = "";
    setText(null);
  };

  return (
    <Input
      type="number"
      step="any"
      {...props}
      value={shownNumber(text, value)}
      onChange={(event) => {
        setText(event.target.value);
        onChange(parseNumber(event.target.value));
      }}
      onBlur={handleBlur}
    />
  );
}
