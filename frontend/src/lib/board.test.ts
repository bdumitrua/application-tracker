import { describe, expect, it } from "vitest";
import { applyMove, buildColumnOrder, moveCard, resolveMove } from "./board";
import type { ApplicationListItem, Status } from "./types";

const card = (
  id: number,
  statusId: number,
  position: number,
): ApplicationListItem => ({
  id,
  company_id: 1,
  company: { id: 1, name: "Acme", website: null, country: null, city: null },
  job_title: "Go developer",
  vacancy_url: null,
  status_id: statusId,
  position,
  source_id: null,
  work_format: null,
  salary_from: null,
  salary_to: null,
  salary_currency: null,
  applied_at: null,
  contact_ids: [],
  resume_ids: [],
  resumes: [],
  field_values: {},
  comments_count: 0,
  created_at: "2026-12-01T10:00:00Z",
  updated_at: "2026-12-01T10:00:00Z",
  highlight: null,
  next_action: null,
});

const statuses: Status[] = [1, 2].map((id) => ({
  id,
  name: `Статус ${id}`,
  color: "slate",
  position: id,
  applications_count: 0,
}));

/** Drops a card at a place of the visible column and says what goes to the server */
function drop(
  cards: ApplicationListItem[],
  cardId: number,
  statusId: number,
  index: number,
) {
  const order = moveCard(
    buildColumnOrder(statuses, cards),
    cardId,
    statusId,
    index,
  );
  return resolveMove(order, cardId, new Map(cards.map((c) => [c.id, c])));
}

describe("resolveMove", () => {
  // positions 1 and 3 are hidden by a filter
  const filtered = [card(10, 1, 0), card(12, 1, 2), card(14, 1, 4)];

  it.each([
    [10, 0],
    [12, 1],
    [14, 2],
  ])(
    "leaves card %i alone when it returns to its own slot of a filtered column",
    (id, index) => {
      expect(drop(filtered, id, 1, index)).toBeNull();
    },
  );

  it.each([
    ["to the top", 14, 1, 0, { statusId: 1, serverIndex: 0 }],
    ["down past a card", 10, 1, 1, { statusId: 1, serverIndex: 3 }],
    ["to the end", 10, 1, 2, { statusId: 1, serverIndex: 4 }],
    ["to an empty column", 12, 2, 0, { statusId: 2, serverIndex: 0 }],
  ])("moves a card %s", (_, id, statusId, index, expected) => {
    expect(drop(filtered, id, statusId, index)).toEqual(expected);
  });

  it("puts a card of another column after the last visible one", () => {
    const cards = [card(1, 1, 0), card(5, 2, 3)];
    expect(drop(cards, 1, 2, 1)).toEqual({ statusId: 2, serverIndex: 4 });
  });
});

describe("applyMove", () => {
  const positions = (list: ApplicationListItem[]) =>
    list.map((c) => [c.id, c.status_id, c.position]);

  it("renumbers both columns like the server does", () => {
    const list = [card(1, 1, 0), card(2, 1, 1), card(3, 2, 0), card(4, 2, 1)];
    expect(
      positions(applyMove(list, { id: 1, statusId: 2, serverIndex: 1 })),
    ).toEqual([
      [1, 2, 1],
      [2, 1, 0],
      [3, 2, 0],
      [4, 2, 2],
    ]);
  });

  it("moves inside a column in both directions", () => {
    const list = [card(1, 1, 0), card(2, 1, 1), card(3, 1, 2)];
    expect(
      positions(applyMove(list, { id: 1, statusId: 1, serverIndex: 2 })),
    ).toEqual([
      [1, 1, 2],
      [2, 1, 0],
      [3, 1, 1],
    ]);
    expect(
      positions(applyMove(list, { id: 3, statusId: 1, serverIndex: 0 })),
    ).toEqual([
      [1, 1, 1],
      [2, 1, 2],
      [3, 1, 0],
    ]);
  });

  it("gives a second move before the refetch a whole index", () => {
    const list = [card(1, 1, 0), card(2, 1, 1), card(3, 2, 0), card(4, 2, 1)];
    const after = applyMove(list, { id: 1, statusId: 2, serverIndex: 1 });
    expect(drop(after, 2, 2, 1)).toEqual({ statusId: 2, serverIndex: 1 });
  });

  it("leaves a list without the card as it is", () => {
    const list = [card(2, 1, 1)];
    expect(applyMove(list, { id: 1, statusId: 1, serverIndex: 0 })).toEqual(
      list,
    );
  });
});
