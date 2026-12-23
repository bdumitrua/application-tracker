import { Check, Clock, Repeat } from "lucide-react";
import { Link } from "react-router";
import { formatWhen } from "@/lib/actionBoard";
import { cn } from "@/lib/cn";
import type { Action } from "@/lib/types";
import { ActionTypeBadge } from "./ActionTypeBadge";

type Props = {
  action: Action;
  now: Date;
  isOverdue: boolean;
  isPending: boolean;
  onDone: () => void;
};

export function ActionCard({
  action,
  now,
  isOverdue,
  isPending,
  onDone,
}: Props) {
  const when = formatWhen(action.date, action.time, now);
  const context = [action.company?.name, action.application?.job_title]
    .filter(Boolean)
    .join(" · ");

  return (
    <div className="group relative rounded-xl border border-border bg-surface-2 transition-colors hover:border-border-strong">
      <Link
        to={`/actions/${action.id}`}
        className="flex flex-col gap-1.5 p-3 pr-11"
      >
        <div className="flex items-center gap-1.5">
          <ActionTypeBadge type={action.type} />
          {action.progress === "in_progress" ? (
            <span className="rounded-md bg-accent/15 px-1.5 py-0.5 text-xs text-accent">
              В процессе
            </span>
          ) : null}
          {action.recurrence ? (
            <Repeat
              className="size-3.5 text-fg-subtle"
              aria-label="Повторяется"
            />
          ) : null}
        </div>
        <p className="line-clamp-2 text-sm font-medium">{action.title}</p>
        {context ? (
          <p className="truncate text-xs text-fg-muted">{context}</p>
        ) : null}
        {when ? (
          <p
            className={cn(
              "inline-flex items-center gap-1 text-xs",
              isOverdue ? "text-danger" : "text-fg-subtle",
            )}
          >
            <Clock className="size-3" />
            {when}
          </p>
        ) : null}
      </Link>
      <button
        type="button"
        onClick={onDone}
        disabled={isPending}
        aria-label="Выполнено"
        title="Выполнено"
        className="absolute top-2.5 right-2.5 flex size-7 items-center justify-center rounded-full border border-border-strong text-fg-subtle transition-colors hover:border-success hover:bg-success/15 hover:text-success disabled:opacity-50"
      >
        <Check className="size-4" />
      </button>
    </div>
  );
}
