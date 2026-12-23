import { DropdownMenu } from "radix-ui";
import { MoreHorizontal } from "lucide-react";
import { cn } from "@/lib/cn";
import { STAGE_COLOR_CLASSES } from "@/lib/labels";
import type { Status } from "@/lib/types";

type Props = {
  currentStatusId: number;
  statuses: Status[];
  onMove: (statusId: number) => void;
};

// The card is draggable: presses inside the menu must not start a drag
const STOP_DRAG = {
  onMouseDown: (event: { stopPropagation: () => void }) =>
    event.stopPropagation(),
  onTouchStart: (event: { stopPropagation: () => void }) =>
    event.stopPropagation(),
  onKeyDown: (event: { stopPropagation: () => void }) =>
    event.stopPropagation(),
};

/** "Move to status" without dragging: the main way on a phone */
export function CardMenu({ currentStatusId, statuses, onMove }: Props) {
  return (
    <DropdownMenu.Root modal={false}>
      <DropdownMenu.Trigger
        aria-label="Действия"
        {...STOP_DRAG}
        onClick={(event) => {
          event.preventDefault();
          event.stopPropagation();
        }}
        className="-mt-0.5 -mr-1 rounded-md p-1 text-fg-subtle opacity-100 transition-opacity hover:bg-surface-3 hover:text-fg data-[state=open]:opacity-100 md:opacity-0 md:group-hover:opacity-100"
      >
        <MoreHorizontal className="size-4" />
      </DropdownMenu.Trigger>
      <DropdownMenu.Portal>
        <DropdownMenu.Content
          align="end"
          sideOffset={4}
          {...STOP_DRAG}
          // the menu is portaled, but React still bubbles its clicks to the card link
          onClick={(event) => event.stopPropagation()}
          className="z-50 min-w-48 animate-pop-in rounded-xl border border-border bg-surface-2 p-1.5 shadow-2xl"
        >
          <DropdownMenu.Label className="px-2 py-1 text-xs text-fg-subtle">
            Переместить в
          </DropdownMenu.Label>
          {statuses.map((status) => (
            <DropdownMenu.Item
              key={status.id}
              disabled={status.id === currentStatusId}
              onSelect={() => onMove(status.id)}
              className="flex cursor-pointer items-center gap-2 rounded-lg px-2 py-1.5 text-sm outline-none data-[disabled]:cursor-default data-[disabled]:opacity-40 data-[highlighted]:bg-surface-3"
            >
              <span
                className={cn(
                  "size-2 rounded-full",
                  STAGE_COLOR_CLASSES[status.color].dot,
                )}
              />
              {status.name}
            </DropdownMenu.Item>
          ))}
        </DropdownMenu.Content>
      </DropdownMenu.Portal>
    </DropdownMenu.Root>
  );
}
