import { describe, expect, it } from "vitest";
import {
  boardCollision,
  columnDropId,
  dropTargetAt,
  placeText,
  targetColumn,
  type DropTarget,
} from "./boardDrop";
import type { Status } from "./types";

const WIDTH = 280;

/** A box in the column standing at `column` (0, 1, 2), columns are 300 apart */
const box = (
  id: DropTarget["id"],
  column: number,
  top: number,
  height: number,
): DropTarget => {
  const left = column * 300;
  return {
    id,
    rect: {
      left,
      right: left + WIDTH,
      top,
      bottom: top + height,
      width: WIDTH,
      height,
    },
  };
};

// two cards, an empty column, one card
const targets = [
  box(columnDropId(1), 0, 100, 800),
  box(10, 0, 110, 120),
  box(11, 0, 240, 120),
  box(columnDropId(2), 1, 100, 800),
  box(columnDropId(3), 2, 100, 800),
  box(12, 2, 110, 120),
];

describe("dropTargetAt", () => {
  it.each<[string, number, number, DropTarget["id"]]>([
    ["the card under the pointer", 100, 300, 11],
    ["the nearest card between two cards", 100, 233, 10],
    ["the last card below all the cards", 100, 800, 11],
    ["an empty column beside a card at the same height", 310, 150, "stage-2"],
    ["an empty column at its far edge", 575, 150, "stage-2"],
    ["the empty column under its header", 400, 60, "stage-2"],
    ["the first card under the header of a column", 700, 60, 12],
    ["the nearest column in the gap between two", 597, 150, 12],
    ["the last column right of the board", 2000, 150, 12],
  ])("takes %s", (_, x, y, id) => {
    expect(dropTargetAt(targets, { x, y })).toBe(id);
  });

  it("takes nothing on a board without columns", () => {
    expect(dropTargetAt([], { x: 0, y: 0 })).toBeNull();
  });
});

const order = { 1: [10, 11], 2: [], 3: [12] };

it.each<[DropTarget["id"], number | null]>([
  ["stage-2", 2],
  [12, 3],
  [99, null],
])("finds the column of the drop target %j", (id, statusId) => {
  expect(targetColumn(order, id)).toBe(statusId);
});

it.each<[DropTarget["id"], string]>([
  [11, "статус «Оффер», место 2"],
  ["stage-2", "статус «Отказ», место 1"],
  [99, "вне доски"],
])("reads the place %j aloud", (id, text) => {
  const statuses: Status[] = ["Оффер", "Отказ", "Архив"].map((name, index) => ({
    id: index + 1,
    name,
    color: "slate",
    position: index,
    applications_count: 0,
  }));
  expect(placeText(order, statuses, id)).toBe(text);
});

describe("boardCollision", () => {
  /** Card 10 is held over the empty column, level with card 12 of the next one */
  const collide = (pointerCoordinates: { x: number; y: number } | null) =>
    boardCollision({
      active: {
        id: 10,
        data: { current: undefined },
        rect: { current: { initial: null, translated: null } },
      },
      collisionRect: { ...box(10, 1, 130, 120).rect },
      droppableRects: new Map(targets.map(({ id, rect }) => [id, rect])),
      droppableContainers: targets.map(({ id, rect }) => ({
        id,
        key: id,
        data: { current: undefined },
        disabled: false,
        node: { current: null },
        rect: { current: rect },
      })),
      pointerCoordinates,
    }).map(({ id }) => id);

  it("picks the empty column under the pointer", () => {
    expect(collide({ x: 420, y: 170 })).toEqual(["stage-2"]);
  });

  it("picks the empty column a card is moved to with the keyboard", () => {
    expect(collide(null)).toEqual(["stage-2"]);
  });
});
