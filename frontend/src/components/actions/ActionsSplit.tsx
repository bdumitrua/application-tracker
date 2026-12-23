import {
  useRef,
  useState,
  type KeyboardEvent,
  type PointerEvent,
  type ReactNode,
} from "react";
import { useStoredState } from "@/hooks/useStoredState";
import {
  CALENDAR_WIDTH,
  calendarWidthAt,
  clampCalendarWidth,
  parseCalendarWidth,
} from "@/lib/actionsLayout";
import { cn } from "@/lib/cn";

type Props = { board: ReactNode; calendar: ReactNode };

/** Board and calendar side by side; the border between them drags within limits */
export function ActionsSplit({ board, calendar }: Props) {
  const [stored, setStored] = useStoredState("actions-calendar-width", []);
  // While dragging the width lives here and is stored once on release
  const [dragged, setDragged] = useState<number | null>(null);
  const areaRef = useRef<HTMLDivElement>(null);
  const width = dragged ?? parseCalendarWidth(stored[0]);
  const save = (value: number) => setStored([String(value)]);

  const handlePointerDown = (e: PointerEvent<HTMLDivElement>) => {
    e.currentTarget.setPointerCapture(e.pointerId);
    setDragged(width);
  };

  const handlePointerMove = (e: PointerEvent<HTMLDivElement>) => {
    const area = areaRef.current?.getBoundingClientRect();
    if (dragged === null || !area) return;
    setDragged(calendarWidthAt(e.clientX, area));
  };

  const handlePointerUp = () => {
    if (dragged === null) return;
    save(dragged);
    setDragged(null);
  };

  const handleKeyDown = (e: KeyboardEvent<HTMLDivElement>) => {
    const step = { ArrowLeft: 1, ArrowRight: -1 }[e.key];
    if (!step) return;
    e.preventDefault();
    save(clampCalendarWidth(width + step * CALENDAR_WIDTH.step));
  };

  return (
    <div
      ref={areaRef}
      className={cn("grid min-h-0 flex-1", dragged !== null && "select-none")}
      style={{ gridTemplateColumns: `minmax(0,1fr) ${width}%` }}
    >
      <div className="flex min-h-0 min-w-0 flex-col">{board}</div>
      <div className="relative min-h-0 min-w-0 border-l border-border">
        <div
          role="separator"
          aria-orientation="vertical"
          aria-label="Ширина календаря"
          aria-valuemin={CALENDAR_WIDTH.min}
          aria-valuemax={CALENDAR_WIDTH.max}
          aria-valuenow={width}
          tabIndex={0}
          title="Потяните, чтобы изменить ширину; двойной клик — по умолчанию"
          className={cn(
            "absolute inset-y-0 -left-1.5 z-10 w-3 cursor-col-resize touch-none outline-none",
            "after:absolute after:inset-y-0 after:left-1/2 after:w-0.5 after:-translate-x-1/2 after:transition-colors",
            "hover:after:bg-accent/60 focus-visible:after:bg-accent",
            dragged !== null && "after:bg-accent",
          )}
          onPointerDown={handlePointerDown}
          onPointerMove={handlePointerMove}
          onPointerUp={handlePointerUp}
          onPointerCancel={handlePointerUp}
          onKeyDown={handleKeyDown}
          onDoubleClick={() => save(CALENDAR_WIDTH.initial)}
        />
        {calendar}
      </div>
    </div>
  );
}
