import { collapseDiff, lineDiff } from "@/lib/resumeHistory";
import { cn } from "@/lib/cn";

type Props = { before: string | null; after: string | null };

const SIGN = { same: " ", added: "+", removed: "−" } as const;

/** Line diff of two texts; long unchanged stretches collapse */
export function TextDiff({ before, after }: Props) {
  const rows = collapseDiff(lineDiff(before, after));
  return (
    <div className="overflow-x-auto rounded-lg border border-border bg-surface-2 py-1 font-mono text-xs leading-5">
      {rows.map((row, index) =>
        row.kind === "skipped" ? (
          // rows have no ids; the list is rebuilt whole and never reordered
          <div key={index} className="px-3 text-fg-subtle italic">
            … {row.count} строк без изменений
          </div>
        ) : (
          <div
            key={index}
            className={cn(
              "flex gap-2 px-3 whitespace-pre-wrap",
              row.kind === "added" && "bg-success/10 text-success",
              row.kind === "removed" && "bg-danger/10 text-danger",
            )}
          >
            <span className="shrink-0 select-none">{SIGN[row.kind]}</span>
            <span className="min-w-0 break-words">{row.text || " "}</span>
          </div>
        ),
      )}
    </div>
  );
}
