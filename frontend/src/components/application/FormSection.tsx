import type { ReactNode } from "react";
import { cn } from "@/lib/cn";

type Props = {
  title: string;
  action?: ReactNode;
  className?: string;
  children: ReactNode;
};

export function FormSection({ title, action, className, children }: Props) {
  return (
    <section
      className={cn(
        "rounded-2xl border border-border bg-surface p-4 md:p-5",
        className,
      )}
    >
      <div className="mb-4 flex items-center justify-between gap-2">
        <h2 className="text-sm font-semibold">{title}</h2>
        {action}
      </div>
      {children}
    </section>
  );
}
