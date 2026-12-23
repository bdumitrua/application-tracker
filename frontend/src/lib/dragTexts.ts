import type { DndContextProps, UniqueIdentifier } from "@dnd-kit/core";

type TextOf = (id: UniqueIdentifier) => string;

/** What a screen reader says about dragging; dnd-kit's own texts are English */
export function dragTexts(
  nameOf: TextOf,
  placeOf: TextOf,
): DndContextProps["accessibility"] {
  return {
    screenReaderInstructions: {
      draggable:
        "Чтобы перенести, нажмите пробел, выберите место стрелками и нажмите пробел ещё раз. Escape отменяет перенос.",
    },
    announcements: {
      onDragStart: ({ active }) => `Перенос: ${nameOf(active.id)}.`,
      onDragOver: ({ over }) =>
        over ? `Место: ${placeOf(over.id)}.` : "Здесь оставить нельзя.",
      onDragEnd: ({ active, over }) =>
        over
          ? `Перенос закончен: ${nameOf(active.id)}, ${placeOf(over.id)}.`
          : `Перенос отменён: ${nameOf(active.id)}.`,
      onDragCancel: ({ active }) => `Перенос отменён: ${nameOf(active.id)}.`,
    },
  };
}
