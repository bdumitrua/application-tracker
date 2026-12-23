import type { ReactNode } from "react";
import { cn } from "@/lib/cn";

type Props = {
  title: string;
  count: number;
  isDanger: boolean;
  children: ReactNode;
};

export function ActionColumn({ title, count, isDanger, children }: Props) {
  return (
    <section className="flex h-full w-[85vw] max-w-80 shrink-0 snap-center flex-col rounded-2xl bg-surface/70 sm:w-72">
      <header className="flex items-center gap-2 px-3 pt-3 pb-2">
        <h2 className="truncate text-sm font-semibold">{title}</h2>
        <span
          className={cn(
            "rounded-full px-1.5 text-xs font-medium",
            isDanger && count > 0
              ? "bg-danger/15 text-danger"
              : "bg-surface-3 text-fg-muted",
          )}
        >
          {count}
        </span>
      </header>
      <div className="mx-1.5 mb-1.5 flex min-h-24 flex-1 flex-col gap-2 overflow-y-auto rounded-xl p-1.5">
        {children}
        {count === 0 ? (
          <p className="flex items-center justify-center rounded-xl border border-dashed border-border py-6 text-xs text-fg-subtle">
            Пусто
          </p>
        ) : null}
      </div>
    </section>
  );
}
