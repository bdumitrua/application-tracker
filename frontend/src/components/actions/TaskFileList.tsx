import { Download, FileText, X } from "lucide-react";
import type { TaskFileRow } from "@/hooks/useTaskFiles";
import { fileSizeLabel } from "@/lib/actionFiles";
import { Button } from "../ui/Button";

type Props = {
  rows: TaskFileRow[];
  isBusy: boolean;
  /** none: the list is read-only */
  onRemove?: (key: string) => void;
};

/** Attached files; a file of a new task has no link until the task is saved */
export function TaskFileList({ rows, isBusy, onRemove }: Props) {
  return (
    <ul className="flex flex-col gap-1.5">
      {rows.map((row) => (
        <li
          key={row.key}
          className="flex items-center gap-2 rounded-lg border border-border bg-surface-2 py-1 pr-1 pl-3 text-sm"
        >
          <FileText className="size-4 shrink-0 text-fg-subtle" />
          {row.href ? (
            <a
              href={row.href}
              target="_blank"
              rel="noopener"
              className="min-w-0 truncate hover:text-accent hover:underline"
            >
              {row.name}
            </a>
          ) : (
            <span className="min-w-0 truncate">{row.name}</span>
          )}
          <span className="shrink-0 text-xs text-fg-subtle">
            {fileSizeLabel(row.size)}
            {row.href ? null : " · загрузится при сохранении"}
          </span>
          <span className="ml-auto flex shrink-0 items-center">
            {row.href ? (
              <a
                href={`${row.href}?download=1`}
                download={row.name}
                aria-label={`Скачать «${row.name}»`}
                className="inline-flex size-7 items-center justify-center rounded-md text-fg-muted hover:bg-surface-3 hover:text-fg"
              >
                <Download className="size-4" />
              </a>
            ) : null}
            {onRemove ? (
              <Button
                variant="ghost"
                size="icon-sm"
                aria-label={`Удалить «${row.name}»`}
                disabled={isBusy}
                onClick={() => onRemove(row.key)}
              >
                <X />
              </Button>
            ) : null}
          </span>
        </li>
      ))}
    </ul>
  );
}
