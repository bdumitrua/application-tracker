import { cn } from "@/lib/cn";
import { STAGE_COLOR_CLASSES } from "@/lib/labels";
import type { StageColor } from "@/lib/types";

type Props = { color: StageColor; label: string };

/** A colored status label of a mailing or a log row */
export function StatusPill({ color, label }: Props) {
  const colors = STAGE_COLOR_CLASSES[color];
  return (
    <span
      className={cn(
        "inline-flex shrink-0 items-center gap-1.5 rounded-full px-2 py-0.5 text-xs whitespace-nowrap",
        colors.soft,
        colors.text,
      )}
    >
      <span className={cn("size-1.5 rounded-full", colors.dot)} />
      {label}
    </span>
  );
}
