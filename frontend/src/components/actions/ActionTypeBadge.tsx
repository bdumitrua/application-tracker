import { ACTION_TYPE_ICONS } from "@/lib/actionIcons";
import { cn } from "@/lib/cn";
import { ACTION_TYPE_CLASSES, ACTION_TYPE_LABELS } from "@/lib/labels";
import type { ActionType } from "@/lib/types";

type Props = { type: ActionType; isLabelShown?: boolean; className?: string };

/** The colored icon of an action type, with its name when asked */
export function ActionTypeBadge({
  type,
  isLabelShown = false,
  className,
}: Props) {
  const Icon = ACTION_TYPE_ICONS[type];
  return (
    <span
      title={ACTION_TYPE_LABELS[type]}
      className={cn(
        "inline-flex shrink-0 items-center gap-1 rounded-md px-1.5 py-0.5 text-xs",
        ACTION_TYPE_CLASSES[type],
        className,
      )}
    >
      <Icon className="size-3.5" />
      {isLabelShown ? ACTION_TYPE_LABELS[type] : null}
    </span>
  );
}
