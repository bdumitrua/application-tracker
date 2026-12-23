import { Popover } from "radix-ui";
import { Check, ChevronDown, Search, X } from "lucide-react";
import { useState } from "react";
import { cn } from "@/lib/cn";
import { fieldClass } from "./Input";

export type PickerOption = { id: number; label: string };

type Props = {
  options: PickerOption[];
  value: number[];
  onChange: (value: number[]) => void;
  isMultiple: boolean;
  placeholder?: string;
  emptyText?: string;
};

/** A searchable dropdown for one or many options; native selects are not used */
export function OptionPicker({
  options,
  value,
  onChange,
  isMultiple,
  placeholder = "Не выбрано",
  emptyText = "Нет вариантов",
}: Props) {
  const [isOpen, setIsOpen] = useState(false);
  const [search, setSearch] = useState("");
  const selected = options.filter((option) => value.includes(option.id));
  const visible = options.filter((option) =>
    option.label.toLowerCase().includes(search.trim().toLowerCase()),
  );

  const handleSelect = (id: number) => {
    if (!isMultiple) {
      onChange(value.includes(id) ? [] : [id]);
      setIsOpen(false);
      return;
    }
    onChange(
      value.includes(id) ? value.filter((v) => v !== id) : [...value, id],
    );
  };

  return (
    <Popover.Root
      open={isOpen}
      onOpenChange={(open) => {
        setIsOpen(open);
        if (!open) setSearch("");
      }}
    >
      <Popover.Trigger
        className={cn(
          fieldClass,
          "flex min-h-9 items-center gap-1.5 py-1 text-left",
        )}
      >
        <span className="flex flex-1 flex-wrap gap-1">
          {selected.length === 0 ? (
            <span className="text-fg-subtle">{placeholder}</span>
          ) : isMultiple ? (
            selected.map((option) => (
              <span
                key={option.id}
                className="rounded-md bg-surface-3 px-2 py-0.5 text-xs"
              >
                {option.label}
              </span>
            ))
          ) : (
            <span>{selected[0]?.label}</span>
          )}
        </span>
        {selected.length > 0 ? (
          <span
            role="button"
            tabIndex={-1}
            aria-label="Очистить"
            onPointerDown={(event) => {
              event.stopPropagation();
              event.preventDefault();
              onChange([]);
            }}
            className="rounded p-0.5 text-fg-subtle hover:text-fg"
          >
            <X className="size-3.5" />
          </span>
        ) : null}
        <ChevronDown className="size-4 shrink-0 text-fg-subtle" />
      </Popover.Trigger>
      <Popover.Portal>
        <Popover.Content
          align="start"
          sideOffset={6}
          className="z-50 w-(--radix-popover-trigger-width) min-w-56 animate-pop-in rounded-xl border border-border bg-surface-2 p-1.5 shadow-2xl"
        >
          {options.length > 6 ? (
            <div className="mb-1 flex items-center gap-2 border-b border-border px-2 pb-1.5">
              <Search className="size-3.5 text-fg-subtle" />
              <input
                autoFocus
                value={search}
                onChange={(event) => setSearch(event.target.value)}
                placeholder="Найти…"
                className="h-7 flex-1 bg-transparent text-sm outline-none placeholder:text-fg-subtle"
              />
            </div>
          ) : null}
          <div className="max-h-64 overflow-y-auto">
            {visible.length === 0 ? (
              <p className="px-2 py-3 text-center text-sm text-fg-subtle">
                {emptyText}
              </p>
            ) : (
              visible.map((option) => (
                <button
                  key={option.id}
                  type="button"
                  onClick={() => handleSelect(option.id)}
                  className="flex w-full items-center gap-2 rounded-lg px-2 py-1.5 text-left text-sm hover:bg-surface-3"
                >
                  <span className="flex-1">{option.label}</span>
                  {value.includes(option.id) ? (
                    <Check className="size-4 text-accent" />
                  ) : null}
                </button>
              ))
            )}
          </div>
        </Popover.Content>
      </Popover.Portal>
    </Popover.Root>
  );
}
