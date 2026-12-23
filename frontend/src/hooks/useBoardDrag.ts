import type {
  DragEndEvent,
  DragOverEvent,
  DragStartEvent,
} from "@dnd-kit/core";
import { useRef, useState } from "react";
import {
  buildColumnOrder,
  findColumn,
  moveCard,
  resolveMove,
  type ColumnOrder,
  type MoveTarget,
} from "@/lib/board";
import { targetColumn } from "@/lib/boardDrop";
import { errorMessage } from "@/lib/api";
import { useMoveApplication } from "@/lib/queries";
import { toast } from "@/lib/toast";
import type { ApplicationListItem, Status } from "@/lib/types";

/**
 * Drag-and-drop state of the board. While a card is dragged the board shows
 * a local order; on drop the move is sent and the cache updated optimistically.
 */
export function useBoardDrag(
  statuses: Status[],
  applications: ApplicationListItem[],
) {
  const [dragOrder, setDragOrder] = useState<ColumnOrder | null>(null);
  const [activeId, setActiveId] = useState<number | null>(null);
  const lastDropAt = useRef(0);
  const move = useMoveApplication();

  const order = dragOrder ?? buildColumnOrder(statuses, applications);
  const byId = new Map(applications.map((item) => [item.id, item]));

  const handleDragStart = (event: DragStartEvent) => {
    setActiveId(Number(event.active.id));
    setDragOrder(buildColumnOrder(statuses, applications));
  };

  const handleDragOver = ({ active, over }: DragOverEvent) => {
    if (!over || !dragOrder) return;
    const cardId = Number(active.id);
    const from = findColumn(dragOrder, cardId);
    const to = targetColumn(dragOrder, over.id);
    if (from === null || to === null || from === to) return;
    const column = dragOrder[to] ?? [];
    const overIndex = column.indexOf(Number(over.id));
    const index = overIndex >= 0 ? overIndex : column.length;
    setDragOrder(moveCard(dragOrder, cardId, to, index));
  };

  const finish = () => {
    setActiveId(null);
    setDragOrder(null);
    lastDropAt.current = Date.now();
  };

  const handleDragEnd = ({ active, over }: DragEndEvent) => {
    if (!over || !dragOrder) return finish();
    const cardId = Number(active.id);
    const to = targetColumn(dragOrder, over.id);
    let finalOrder = dragOrder;
    if (to !== null) {
      const overIndex = (dragOrder[to] ?? []).indexOf(Number(over.id));
      if (overIndex >= 0)
        finalOrder = moveCard(dragOrder, cardId, to, overIndex);
    }
    const target = resolveMove(finalOrder, cardId, byId);
    finish();
    if (target) moveTo(cardId, target);
  };

  const moveTo = (id: number, target: MoveTarget) => {
    // mutate() would report only the last of quick moves, and none after the board is left
    move
      .mutateAsync({ id, ...target })
      .catch((error: unknown) => toast.error(errorMessage(error)));
  };

  /** "Move to status" from the card menu: the card goes to the top */
  const moveToStatus = (id: number, statusId: number) =>
    moveTo(id, { statusId, serverIndex: 0 });

  return {
    order,
    activeCard: activeId === null ? null : (byId.get(activeId) ?? null),
    byId,
    handleDragStart,
    handleDragOver,
    handleDragEnd,
    handleDragCancel: finish,
    moveToStatus,
    /** a click right after a drop is the end of the drag, not a click */
    isJustDropped: () => Date.now() - lastDropAt.current < 250,
  };
}
