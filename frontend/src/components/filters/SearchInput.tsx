import { Search, X } from "lucide-react";
import { useEffect, useRef, useState } from "react";
import { cn } from "@/lib/cn";
import { fieldClass } from "../ui/Input";

type Props = {
  value: string;
  onChange: (value: string) => void;
  placeholder?: string;
};

const DEBOUNCE_MS = 300;

/** Full-text search box; the URL updates after the user pauses typing */
export function SearchInput({
  value,
  onChange,
  placeholder = "Поиск по всему: компания, заметки, комментарии…",
}: Props) {
  const [text, setText] = useState(value);
  const [lastValue, setLastValue] = useState(value);
  const timer = useRef<ReturnType<typeof setTimeout> | null>(null);

  // The URL changed from outside (reset, back button): show its value
  if (value !== lastValue) {
    setLastValue(value);
    setText(value);
  }

  // the page may be left within the pause: its address must not come back
  useEffect(
    () => () => {
      if (timer.current) clearTimeout(timer.current);
    },
    [],
  );

  const handleChange = (next: string) => {
    setText(next);
    if (timer.current) clearTimeout(timer.current);
    timer.current = setTimeout(() => {
      // the URL keeps no spaces around the text: a space before the next word is not a change from outside
      setLastValue(next.trim());
      onChange(next);
    }, DEBOUNCE_MS);
  };

  return (
    <div className="relative min-w-0 flex-1 sm:max-w-sm">
      <Search className="pointer-events-none absolute top-1/2 left-3 size-4 -translate-y-1/2 text-fg-subtle" />
      <input
        type="search"
        value={text}
        onChange={(event) => handleChange(event.target.value)}
        placeholder={placeholder}
        className={cn(
          fieldClass,
          "h-9 pr-8 pl-9 [&::-webkit-search-cancel-button]:hidden",
        )}
      />
      {text ? (
        <button
          type="button"
          onClick={() => handleChange("")}
          aria-label="Очистить поиск"
          className="absolute top-1/2 right-2 -translate-y-1/2 rounded p-0.5 text-fg-subtle hover:text-fg"
        >
          <X className="size-4" />
        </button>
      ) : null}
    </div>
  );
}
