import type { ComponentProps } from "react";
import { cn } from "@/lib/cn";

export const fieldClass =
  "w-full rounded-lg border border-border bg-surface-2 px-3 text-sm text-fg placeholder:text-fg-subtle transition-colors outline-none hover:border-border-strong focus:border-accent/70 focus:ring-2 focus:ring-accent/20 disabled:opacity-50 aria-invalid:border-danger/70";

export function Input({ className, ...props }: ComponentProps<"input">) {
  return <input className={cn(fieldClass, "h-9", className)} {...props} />;
}
