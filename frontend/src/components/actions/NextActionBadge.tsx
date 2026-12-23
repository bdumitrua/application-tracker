import { columnOf, formatWhen } from "@/lib/actionBoard";
import { ACTION_TYPE_ICONS } from "@/lib/actionIcons";
import { cn } from "@/lib/cn";
import { ACTION_TYPE_LABELS } from "@/lib/labels";
import type { NextAction } from "@/lib/types";

type Props = { nextAction: NextAction };

/** The nearest open action of an application: type icon and short date */
export function NextActionBadge({ nextAction }: Props) {
  // a list re-renders often enough for "today" to stay right
  const now = new Date();
  const Icon = ACTION_TYPE_ICONS[nextAction.type];
  const isOverdue = columnOf(nextAction, now) === "overdue";
  const when = formatWhen(nextAction.date, nextAction.time, now) ?? "без срока";

  return (
    <span
      title={`Ближайшее: ${ACTION_TYPE_LABELS[nextAction.type]}`}
      className={cn(
        "inline-flex shrink-0 items-center gap-1 rounded-md px-1.5 py-0.5 text-xs",
        isOverdue ? "bg-danger/15 text-danger" : "bg-accent/12 text-accent",
      )}
    >
      <Icon className="size-3" />
      {when}
    </span>
  );
}
