import { useSortable } from "@dnd-kit/sortable";
import { CSS } from "@dnd-kit/utilities";
import { GripVertical } from "lucide-react";
import type { ReactNode } from "react";
import { cn } from "@/lib/cn";

type Props = { id: number; children: ReactNode };

export function SortableRow({ id, children }: Props) {
  const {
    attributes,
    listeners,
    setNodeRef,
    setActivatorNodeRef,
    transform,
    transition,
    isDragging,
  } = useSortable({
    id,
    attributes: { roleDescription: "кнопка переноса" },
  });
  return (
    <li
      ref={setNodeRef}
      style={{ transform: CSS.Translate.toString(transform), transition }}
      className={cn(
        "flex items-center gap-2 rounded-xl border border-border bg-surface-2 py-1.5 pr-1.5 pl-1",
        isDragging && "relative z-10 border-accent/50 shadow-xl",
      )}
    >
      <button
        ref={setActivatorNodeRef}
        type="button"
        aria-label="Перетащить"
        className="cursor-grab touch-none rounded p-1 text-fg-subtle hover:text-fg active:cursor-grabbing"
        {...attributes}
        {...listeners}
      >
        <GripVertical className="size-4" />
      </button>
      {children}
    </li>
  );
}
