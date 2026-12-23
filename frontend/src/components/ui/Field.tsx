import type { ReactNode } from "react";
import { cn } from "@/lib/cn";

type Props = {
  label: string;
  error?: string;
  hint?: string;
  className?: string;
  /** an action next to the label, e.g. "remove field" */
  action?: ReactNode;
  children: ReactNode;
};

export function Field({
  label,
  error,
  hint,
  className,
  action,
  children,
}: Props) {
  return (
    <div className={cn("flex flex-col gap-1.5", className)}>
      <div className="flex min-h-5 items-center justify-between gap-2">
        <span className="text-xs font-medium text-fg-muted">{label}</span>
        {action}
      </div>
      {children}
      {error ? (
        <span className="text-xs text-danger">{error}</span>
      ) : hint ? (
        <span className="text-xs text-fg-subtle">{hint}</span>
      ) : null}
    </div>
  );
}
