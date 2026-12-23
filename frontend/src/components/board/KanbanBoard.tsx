import {
  DndContext,
  DragOverlay,
  KeyboardCode,
  KeyboardSensor,
  MouseSensor,
  TouchSensor,
  useSensor,
  useSensors,
} from "@dnd-kit/core";
import { sortableKeyboardCoordinates } from "@dnd-kit/sortable";
import { useBoardDrag } from "@/hooks/useBoardDrag";
import { boardCollision, placeText } from "@/lib/boardDrop";
import { dragTexts } from "@/lib/dragTexts";
import type { ApplicationListItem, Dictionaries } from "@/lib/types";
import { ApplicationCard } from "./ApplicationCard";
import { SortableCard } from "./SortableCard";
import { StageColumn } from "./StageColumn";

type Props = {
  dictionaries: Dictionaries;
  applications: ApplicationListItem[];
  /** status ids picked in the filter: only their columns are shown */
  shownStatusIds: number[];
};

/** Enter is left to the link of a card and only ends a drag */
const KEYBOARD_CODES = {
  start: [KeyboardCode.Space],
  cancel: [KeyboardCode.Esc],
  end: [KeyboardCode.Space, KeyboardCode.Enter, KeyboardCode.Tab],
};

export function KanbanBoard({
  dictionaries,
  applications,
  shownStatusIds,
}: Props) {
  const { statuses, sources } = dictionaries;
  const columns =
    shownStatusIds.length > 0
      ? statuses.filter((s) => shownStatusIds.includes(s.id))
      : statuses;
  const drag = useBoardDrag(statuses, applications);
  const sensors = useSensors(
    useSensor(MouseSensor, { activationConstraint: { distance: 6 } }),
    // a long press on a phone, so a swipe still scrolls the board
    useSensor(TouchSensor, {
      activationConstraint: { delay: 250, tolerance: 8 },
    }),
    useSensor(KeyboardSensor, {
      coordinateGetter: sortableKeyboardCoordinates,
      keyboardCodes: KEYBOARD_CODES,
    }),
  );
  const sourceName = (id: number | null) =>
    sources.find((source) => source.id === id)?.name ?? null;

  return (
    <DndContext
      sensors={sensors}
      collisionDetection={boardCollision}
      accessibility={dragTexts(
        (id) => drag.byId.get(Number(id))?.company.name ?? "карточка",
        (id) => placeText(drag.order, statuses, id),
      )}
      onDragStart={drag.handleDragStart}
      onDragOver={drag.handleDragOver}
      onDragEnd={drag.handleDragEnd}
      onDragCancel={drag.handleDragCancel}
    >
      <div
        className="flex min-h-0 flex-1 snap-x snap-mandatory gap-3 overflow-x-auto px-4 py-4 md:snap-none md:px-6"
        onClickCapture={(event) => {
          if (drag.isJustDropped()) {
            event.preventDefault();
            event.stopPropagation();
          }
        }}
      >
        {columns.map((status) => {
          const cardIds = drag.order[status.id] ?? [];
          return (
            <StageColumn key={status.id} status={status} cardIds={cardIds}>
              {cardIds.map((id) => {
                const application = drag.byId.get(id);
                if (!application) return null;
                return (
                  <SortableCard key={id} id={id}>
                    {(isDragging) => (
                      <ApplicationCard
                        application={application}
                        sourceName={sourceName(application.source_id)}
                        statuses={statuses}
                        onMove={(statusId) => drag.moveToStatus(id, statusId)}
                        isPlaceholder={isDragging}
                      />
                    )}
                  </SortableCard>
                );
              })}
            </StageColumn>
          );
        })}
      </div>
      <DragOverlay>
        {drag.activeCard ? (
          <ApplicationCard
            application={drag.activeCard}
            sourceName={sourceName(drag.activeCard.source_id)}
            statuses={statuses}
            onMove={() => undefined}
            isOverlay
          />
        ) : null}
      </DragOverlay>
    </DndContext>
  );
}
