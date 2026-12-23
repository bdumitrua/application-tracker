import type { ApplicationListItem, Status } from "./types";

/** Card ids of each column, in board order; keys are status ids */
export type ColumnOrder = Record<number, number[]>;

export function buildColumnOrder(
  statuses: Status[],
  applications: ApplicationListItem[],
): ColumnOrder {
  const order: ColumnOrder = {};
  for (const status of statuses) order[status.id] = [];
  const sorted = [...applications].sort((a, b) => a.position - b.position);
  for (const application of sorted) {
    order[application.status_id]?.push(application.id);
  }
  return order;
}

export function findColumn(order: ColumnOrder, cardId: number): number | null {
  for (const [statusId, cardIds] of Object.entries(order)) {
    if (cardIds.includes(cardId)) return Number(statusId);
  }
  return null;
}

/** Moves a card inside the order; `index` is its place in the target column */
export function moveCard(
  order: ColumnOrder,
  cardId: number,
  toStatusId: number,
  index: number,
): ColumnOrder {
  const next: ColumnOrder = {};
  for (const [statusId, cardIds] of Object.entries(order)) {
    next[Number(statusId)] = cardIds.filter((id) => id !== cardId);
  }
  const target = next[toStatusId] ?? [];
  const clamped = Math.max(0, Math.min(index, target.length));
  next[toStatusId] = [
    ...target.slice(0, clamped),
    cardId,
    ...target.slice(clamped),
  ];
  return next;
}

export type MoveTarget = {
  statusId: number;
  /** 0-based index in the full server column (filters may hide cards) */
  serverIndex: number;
};

/**
 * Where the dropped card goes on the server, null when it is back in its own
 * slot. The board may show only some cards of a column (filters), so the index
 * comes from the neighbours' server positions, which are contiguous 0..n-1
 * inside a column.
 */
export function resolveMove(
  order: ColumnOrder,
  cardId: number,
  byId: Map<number, ApplicationListItem>,
): MoveTarget | null {
  const statusId = findColumn(order, cardId);
  const moved = byId.get(cardId);
  if (statusId === null || !moved) return null;
  const column = (order[statusId] ?? []).flatMap((id) => byId.get(id) ?? []);
  const index = column.indexOf(moved);
  const next = column[index + 1];
  const previous = column[index - 1];
  const isSameColumn = moved.status_id === statusId;
  const isOwnSlot =
    isSameColumn &&
    (!previous || previous.position < moved.position) &&
    (!next || next.position > moved.position);
  if (isOwnSlot) return null;

  /** The neighbour's index once the card has left its old place */
  const indexOf = (neighbour: ApplicationListItem) =>
    isSameColumn && moved.position < neighbour.position
      ? neighbour.position - 1
      : neighbour.position;
  if (next) return { statusId, serverIndex: indexOf(next) };
  if (previous) return { statusId, serverIndex: indexOf(previous) + 1 };
  return { statusId, serverIndex: 0 };
}

/** Where a card is now: the move that brings it back */
export function placeOf(
  list: ApplicationListItem[],
  id: number,
): MoveTarget | null {
  const item = list.find((one) => one.id === id);
  return item ? { statusId: item.status_id, serverIndex: item.position } : null;
}

/**
 * The list right after a move, renumbered like the server does it, so another
 * move before the refetch reads true positions. Hidden cards need no attention:
 * the shown ones shift by the same rule with or without them.
 */
export function applyMove(
  list: ApplicationListItem[],
  { id, statusId, serverIndex }: MoveTarget & { id: number },
): ApplicationListItem[] {
  const moved = list.find((item) => item.id === id);
  if (!moved) return list;
  return list.map((item) => {
    if (item.id === id)
      return { ...item, status_id: statusId, position: serverIndex };
    let { position } = item;
    if (item.status_id === moved.status_id && position > moved.position)
      position -= 1;
    if (item.status_id === statusId && position >= serverIndex) position += 1;
    return position === item.position ? item : { ...item, position };
  });
}
