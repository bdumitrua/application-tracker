import { useRef, useState } from "react";
import { nameToSave } from "@/lib/inlineName";

type Props = {
  value: string;
  /** false when the name was refused; the caller shows why */
  onSave: (value: string) => Promise<boolean>;
  label: string;
};

/** A name edited in place: saved on Enter or blur, Escape reverts */
export function InlineName({ value, onSave, label }: Props) {
  const [text, setText] = useState(value);
  const [lastValue, setLastValue] = useState(value);
  const isReverted = useRef(false);

  // the saved name changed on the server: show it
  if (value !== lastValue) {
    setLastValue(value);
    setText(value);
  }

  const handleBlur = async () => {
    const name = nameToSave(text, value, isReverted.current);
    isReverted.current = false;
    if (name === null) return setText(value);
    const isSaved = await onSave(name);
    // back to the saved name, unless it is being edited again
    if (!isSaved) setText((current) => (current === text ? value : current));
  };

  return (
    <input
      aria-label={label}
      value={text}
      onChange={(e) => setText(e.target.value)}
      onBlur={handleBlur}
      onKeyDown={(e) => {
        if (e.key === "Enter") e.currentTarget.blur();
        if (e.key === "Escape") {
          // the blur handler still sees the edited text of this render
          isReverted.current = true;
          e.currentTarget.blur();
        }
      }}
      className="h-8 min-w-0 flex-1 rounded-md border border-transparent bg-transparent px-2 text-sm outline-none hover:border-border focus:border-accent/70 focus:bg-surface-3"
    />
  );
}
