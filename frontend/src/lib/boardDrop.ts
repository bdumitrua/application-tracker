// Where a dragged card lands: drop targets are the cards and the columns of the board
import {
  closestCorners,
  type ClientRect,
  type CollisionDetection,
  type UniqueIdentifier,
} from "@dnd-kit/core";
import { findColumn, type ColumnOrder } from "./board";
import type { Status } from "./types";

const COLUMN_PREFIX = "stage-";

export type DropTarget = { id: UniqueIdentifier; rect: ClientRect };

type Point = { x: number; y: number };

export function columnDropId(statusId: number): string {
  return `${COLUMN_PREFIX}${statusId}`;
}

function isColumn(id: UniqueIdentifier): id is string {
  return typeof id === "string" && id.startsWith(COLUMN_PREFIX);
}

/** Column of a drop target: a column itself or a card inside it */
export function targetColumn(
  order: ColumnOrder,
  id: UniqueIdentifier,
): number | null {
  if (isColumn(id)) return Number(id.slice(COLUMN_PREFIX.length));
  return findColumn(order, Number(id));
}

/** The place of a drop target for a screen reader */
export function placeText(
  order: ColumnOrder,
  statuses: Status[],
  id: UniqueIdentifier,
): string {
  const statusId = targetColumn(order, id);
  const status = statuses.find((item) => item.id === statusId);
  if (!status) return "вне доски";
  const column = order[status.id] ?? [];
  const index = isColumn(id) ? column.length : column.indexOf(Number(id));
  return `статус «${status.name}», место ${index + 1}`;
}

/** 0 inside the segment, otherwise the way to its nearest end */
function distance(value: number, start: number, end: number): number {
  return Math.max(start - value, value - end, 0);
}

function nearest(
  targets: DropTarget[],
  distanceTo: (rect: ClientRect) => number,
): DropTarget | null {
  let best: DropTarget | null = null;
  for (const target of targets) {
    if (!best || distanceTo(target.rect) < distanceTo(best.rect)) best = target;
  }
  return best;
}

/** The cards of the column nearest to `x`, or that column itself when it is empty */
function targetsOfColumn(targets: DropTarget[], x: number): DropTarget[] {
  const column = nearest(
    targets.filter(({ id }) => isColumn(id)),
    (rect) => distance(x, rect.left, rect.right),
  );
  if (!column) return [];
  const cards = targets.filter(({ id, rect }) => {
    const center = rect.left + rect.width / 2;
    return (
      !isColumn(id) &&
      distance(center, column.rect.left, column.rect.right) === 0
    );
  });
  return cards.length > 0 ? cards : [column];
}

export function dropTargetAt(
  targets: DropTarget[],
  { x, y }: Point,
): UniqueIdentifier | null {
  const target = nearest(targetsOfColumn(targets, x), (rect) =>
    distance(y, rect.top, rect.bottom),
  );
  return target?.id ?? null;
}

/**
 * The column is always the one under the pointer. Comparing corners over the
 * whole board, as dnd-kit does, takes a neighbour's card instead of an empty
 * column: the corners of a tall empty column are farther away.
 */
export const boardCollision: CollisionDetection = (args) => {
  const { collisionRect, droppableContainers, pointerCoordinates } = args;
  const targets = droppableContainers.flatMap(({ id }) => {
    const rect = args.droppableRects.get(id);
    return rect ? [{ id, rect }] : [];
  });
  if (pointerCoordinates) {
    const id = dropTargetAt(targets, pointerCoordinates);
    return id === null ? [] : [{ id }];
  }
  // moved with the keyboard: the card itself shows the place
  const center = collisionRect.left + collisionRect.width / 2;
  const ids = targetsOfColumn(targets, center).map(({ id }) => id);
  return closestCorners({
    ...args,
    droppableContainers: droppableContainers.filter(({ id }) =>
      ids.includes(id),
    ),
  });
};
