import { useDroppable } from "@dnd-kit/core";
import {
  SortableContext,
  verticalListSortingStrategy,
} from "@dnd-kit/sortable";
import { Plus } from "lucide-react";
import { Link } from "react-router";
import type { ReactNode } from "react";
import { cn } from "@/lib/cn";
import { STAGE_COLOR_CLASSES } from "@/lib/labels";
import type { Status } from "@/lib/types";
import { columnDropId } from "@/hooks/useBoardDrag";

type Props = { status: Status; cardIds: number[]; children: ReactNode };

export function StageColumn({ status, cardIds, children }: Props) {
  const { setNodeRef, isOver } = useDroppable({ id: columnDropId(status.id) });
  const colors = STAGE_COLOR_CLASSES[status.color];

  return (
    <section className="flex h-full w-[85vw] max-w-80 shrink-0 snap-center flex-col rounded-2xl bg-surface/70 sm:w-72">
      <header className="flex items-center gap-2 px-3 pt-3 pb-2">
        <span className={cn("size-2.5 rounded-full", colors.dot)} />
        <h2 className="truncate text-sm font-semibold">{status.name}</h2>
        <span
          className={cn(
            "rounded-full px-1.5 text-xs font-medium",
            colors.soft,
            colors.text,
          )}
        >
          {cardIds.length}
        </span>
        <Link
          to={`/applications/new?stage=${status.id}`}
          aria-label={`Добавить в «${status.name}»`}
          className="ml-auto rounded-md p-1 text-fg-subtle transition-colors hover:bg-surface-3 hover:text-fg"
        >
          <Plus className="size-4" />
        </Link>
      </header>
      <SortableContext items={cardIds} strategy={verticalListSortingStrategy}>
        <div
          ref={setNodeRef}
          className={cn(
            "mx-1.5 mb-1.5 flex min-h-24 flex-1 flex-col gap-2 overflow-y-auto rounded-xl p-1.5 transition-colors",
            isOver && "bg-surface-3/50",
          )}
        >
          {children}
          {cardIds.length === 0 ? (
            <p className="flex items-center justify-center rounded-xl border border-dashed border-border py-6 text-xs text-fg-subtle">
              Перетащите сюда
            </p>
          ) : null}
        </div>
      </SortableContext>
    </section>
  );
}
