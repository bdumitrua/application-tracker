import type { ReactNode } from "react";

type Props = { title: string; children: ReactNode };

export function FilterGroup({ title, children }: Props) {
  return (
    <section className="flex flex-col gap-2">
      <h3 className="text-xs font-medium tracking-wide text-fg-subtle uppercase">
        {title}
      </h3>
      <div className="flex flex-wrap gap-1.5">{children}</div>
    </section>
  );
}
