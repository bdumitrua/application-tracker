import { cn } from "@/lib/cn";
import { STAGE_COLOR_CLASSES } from "@/lib/labels";
import type { Status } from "@/lib/types";

type Props = { status: Status | undefined };

export function StageBadge({ status }: Props) {
  if (!status) return <span className="text-fg-subtle">—</span>;
  const colors = STAGE_COLOR_CLASSES[status.color];
  return (
    <span
      className={cn(
        "inline-flex items-center gap-1.5 rounded-full px-2 py-0.5 text-xs whitespace-nowrap",
        colors.soft,
        colors.text,
      )}
    >
      <span className={cn("size-1.5 rounded-full", colors.dot)} />
      {status.name}
    </span>
  );
}
