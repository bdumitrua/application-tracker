import { Check, Repeat, RotateCcw } from "lucide-react";
import { Link } from "react-router";
import { columnOf, formatWhen } from "@/lib/actionBoard";
import { cn } from "@/lib/cn";
import { ACTION_PROGRESS_LABELS } from "@/lib/labels";
import type { Action, ActionProgress } from "@/lib/types";
import { Button } from "../ui/Button";
import { ActionTypeBadge } from "./ActionTypeBadge";

type Props = {
  action: Action;
  now: Date;
  isPending: boolean;
  onProgress: (progress: ActionProgress) => void;
};

/** One line of the actions list on an application or company page */
export function ActionRow({ action, now, isPending, onProgress }: Props) {
  const isOpen =
    action.progress === "planned" || action.progress === "in_progress";
  const isOverdue = isOpen && columnOf(action, now) === "overdue";
  const status = isOpen
    ? (formatWhen(action.date, action.time, now) ?? "без срока")
    : ACTION_PROGRESS_LABELS[action.progress];

  return (
    <li className="flex items-center gap-1">
      <Link
        to={`/actions/${action.id}`}
        className={cn(
          "flex min-w-0 flex-1 items-center gap-2 rounded-lg px-2 py-2 hover:bg-surface-2",
          !isOpen && "opacity-60",
        )}
      >
        <ActionTypeBadge type={action.type} />
        <span
          className={cn(
            "min-w-0 flex-1 truncate text-sm",
            action.progress === "cancelled" && "line-through",
          )}
        >
          {action.title}
        </span>
        {action.recurrence ? (
          <Repeat className="size-3.5 shrink-0 text-fg-subtle" />
        ) : null}
        <span
          className={cn(
            "shrink-0 text-xs",
            isOverdue ? "text-danger" : "text-fg-subtle",
          )}
        >
          {status}
        </span>
      </Link>
      <Button
        size="icon-sm"
        variant="ghost"
        disabled={isPending}
        aria-label={isOpen ? "Выполнено" : "Вернуть в работу"}
        title={isOpen ? "Выполнено" : "Вернуть в работу"}
        onClick={() => onProgress(isOpen ? "done" : "planned")}
      >
        {isOpen ? <Check /> : <RotateCcw />}
      </Button>
    </li>
  );
}
