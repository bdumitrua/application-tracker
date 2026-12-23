import { Popover } from "radix-ui";
import { cn } from "@/lib/cn";
import { STAGE_COLOR_CLASSES, STAGE_COLOR_LABELS } from "@/lib/labels";
import { STAGE_COLORS, type StageColor } from "@/lib/types";

type Props = { value: StageColor; onChange: (color: StageColor) => void };

export function ColorPicker({ value, onChange }: Props) {
  return (
    <Popover.Root>
      <Popover.Trigger
        aria-label={`Цвет: ${STAGE_COLOR_LABELS[value]}`}
        className="flex size-8 shrink-0 items-center justify-center rounded-md hover:bg-surface-3"
      >
        <span
          className={cn(
            "size-3.5 rounded-full",
            STAGE_COLOR_CLASSES[value].dot,
          )}
        />
      </Popover.Trigger>
      <Popover.Portal>
        <Popover.Content
          sideOffset={4}
          align="start"
          className="z-50 grid animate-pop-in grid-cols-4 gap-1 rounded-xl border border-border bg-surface-2 p-2 shadow-2xl"
        >
          {STAGE_COLORS.map((color) => (
            <Popover.Close
              key={color}
              aria-label={STAGE_COLOR_LABELS[color]}
              onClick={() => onChange(color)}
              className={cn(
                "flex size-8 items-center justify-center rounded-lg hover:bg-surface-3",
                color === value && "bg-surface-3 ring-1 ring-border-strong",
              )}
            >
              <span
                className={cn(
                  "size-4 rounded-full",
                  STAGE_COLOR_CLASSES[color].dot,
                )}
              />
            </Popover.Close>
          ))}
        </Popover.Content>
      </Popover.Portal>
    </Popover.Root>
  );
}
