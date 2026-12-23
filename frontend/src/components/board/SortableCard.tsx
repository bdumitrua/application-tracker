import { useSortable } from "@dnd-kit/sortable";
import { CSS } from "@dnd-kit/utilities";
import { Link } from "react-router";
import type { ReactNode } from "react";

type Props = { id: number; children: (isDragging: boolean) => ReactNode };

export function SortableCard({ id, children }: Props) {
  const {
    attributes,
    listeners,
    setNodeRef,
    transform,
    transition,
    isDragging,
  } = useSortable({
    id,
    // the card stays a link: Enter opens it, Space starts a drag
    attributes: { role: "link", roleDescription: "карточка, можно перенести" },
  });
  return (
    <Link
      ref={setNodeRef}
      to={`/applications/${id}`}
      style={{ transform: CSS.Translate.toString(transform), transition }}
      className="block touch-manipulation rounded-xl outline-none focus-visible:ring-2 focus-visible:ring-accent/60"
      {...attributes}
      {...listeners}
    >
      {children(isDragging)}
    </Link>
  );
}
