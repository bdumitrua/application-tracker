import { Popover } from "radix-ui";
import { Check, Columns3 } from "lucide-react";
import { toggleValue } from "@/lib/filters";
import type { TableColumn } from "@/lib/tableColumns";
import { Button } from "../ui/Button";

type Props<Row, K extends string> = {
  columns: TableColumn<Row, K>[];
  visible: string[];
  onChange: (visible: string[]) => void;
};

export function ColumnPicker<Row, K extends string>({
  columns,
  visible,
  onChange,
}: Props<Row, K>) {
  return (
    <Popover.Root>
      <Popover.Trigger asChild>
        <Button aria-label="Колонки">
          <Columns3 />
          <span className="hidden sm:inline">Колонки</span>
        </Button>
      </Popover.Trigger>
      <Popover.Portal>
        <Popover.Content
          align="end"
          sideOffset={6}
          className="z-50 max-h-[70dvh] w-60 animate-pop-in overflow-y-auto rounded-xl border border-border bg-surface-2 p-1.5 shadow-2xl"
        >
          {columns.map((column) => {
            const isOn = visible.includes(column.id);
            return (
              <button
                key={column.id}
                type="button"
                disabled={column.isPrimary}
                onClick={() => onChange(toggleValue(visible, column.id))}
                className="flex w-full items-center gap-2 rounded-lg px-2 py-1.5 text-left text-sm hover:bg-surface-3 disabled:opacity-50"
              >
                <span className="flex size-4 items-center justify-center rounded border border-border-strong">
                  {isOn ? <Check className="size-3 text-accent" /> : null}
                </span>
                <span className="truncate">{column.label}</span>
              </button>
            );
          })}
        </Popover.Content>
      </Popover.Portal>
    </Popover.Root>
  );
}
