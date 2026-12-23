import { Search, X } from "lucide-react";
import { useEffect, useRef, useState } from "react";
import { cn } from "@/lib/cn";
import { followUrl, openSearchBox, sendText, typeText } from "@/lib/searchBox";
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
  const [box, setBox] = useState(() => openSearchBox(value));
  const { text } = box;
  const timer = useRef<ReturnType<typeof setTimeout> | null>(null);

  if (value !== box.url) setBox(followUrl(box, value));

  // the page may be left within the pause: its address must not come back
  useEffect(
    () => () => {
      if (timer.current) clearTimeout(timer.current);
    },
    [],
  );

  const handleChange = (next: string) => {
    setBox((current) => typeText(current, next));
    if (timer.current) clearTimeout(timer.current);
    timer.current = setTimeout(() => {
      setBox((current) => sendText(current, next));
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
