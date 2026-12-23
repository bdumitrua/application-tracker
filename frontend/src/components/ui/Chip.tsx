import type { ComponentProps } from "react";
import { cn } from "@/lib/cn";

type Props = ComponentProps<"button"> & { isActive: boolean };

/** One option of a choice: the project uses chips instead of native selects */
export function Chip({
  isActive,
  className,
  type = "button",
  ...props
}: Props) {
  return (
    <button
      type={type}
      aria-pressed={isActive}
      className={cn(
        "inline-flex h-8 items-center gap-1.5 rounded-full border px-3 text-sm transition-colors outline-none focus-visible:ring-2 focus-visible:ring-accent/60",
        isActive
          ? "border-accent/60 bg-accent/15 text-fg"
          : "border-border bg-surface-2 text-fg-muted hover:border-border-strong hover:text-fg",
        className,
      )}
      {...props}
    />
  );
}
