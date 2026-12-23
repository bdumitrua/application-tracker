import { ArrowDown, ArrowUp, FileText, X } from "lucide-react";
import { fileSizeLabel } from "@/lib/actionFiles";
import type { MailingFile } from "@/lib/types";
import { Button } from "../ui/Button";

type Props = {
  files: MailingFile[];
  isBusy: boolean;
  onMove: (index: number, step: -1 | 1) => void;
  onRemove: (id: number) => void;
};

/** Files in album order, each movable up and down */
export function MailingFileList({ files, isBusy, onMove, onRemove }: Props) {
  return (
    <ol className="flex flex-col gap-1.5">
      {files.map((file, index) => (
        <li
          key={file.id}
          className="flex items-center gap-2 rounded-lg border border-border bg-surface-2 py-1 pr-1 pl-3 text-sm"
        >
          <FileText className="size-4 shrink-0 text-fg-subtle" />
          <a
            href={`/api/mailing-files/${file.id}`}
            target="_blank"
            rel="noopener"
            className="min-w-0 truncate hover:text-accent hover:underline"
          >
            {file.name}
          </a>
          <span className="shrink-0 text-xs text-fg-subtle">
            {fileSizeLabel(file.size)}
          </span>
          <span className="ml-auto flex shrink-0 items-center">
            <Button
              variant="ghost"
              size="icon-sm"
              aria-label={`Поднять «${file.name}»`}
              disabled={index === 0}
              onClick={() => onMove(index, -1)}
            >
              <ArrowUp />
            </Button>
            <Button
              variant="ghost"
              size="icon-sm"
              aria-label={`Опустить «${file.name}»`}
              disabled={index === files.length - 1}
              onClick={() => onMove(index, 1)}
            >
              <ArrowDown />
            </Button>
            <Button
              variant="ghost"
              size="icon-sm"
              aria-label={`Удалить «${file.name}»`}
              disabled={isBusy}
              onClick={() => onRemove(file.id)}
            >
              <X />
            </Button>
          </span>
        </li>
      ))}
    </ol>
  );
}
