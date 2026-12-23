import { ArrowRight, Pencil, Trash2 } from "lucide-react";
import { useState } from "react";
import { useUnsavedMark } from "@/hooks/useUnsavedMark";
import { formatDateTime } from "@/lib/format";
import type { Comment } from "@/lib/types";
import { Button } from "../ui/Button";
import { Textarea } from "../ui/Textarea";

type Props = {
  comment: Comment;
  onUpdate: (body: string) => Promise<boolean>;
  onDelete: () => void;
};

export function CommentItem({ comment, onUpdate, onDelete }: Props) {
  const [editText, setEditText] = useState<string | null>(null);
  useUnsavedMark(editText !== null && editText !== (comment.body ?? ""));

  if (comment.type === "status_change") {
    return (
      <li className="flex items-center gap-2 py-1 pl-1 text-xs text-fg-subtle">
        <span className="size-1.5 rounded-full bg-border-strong" />
        <span>{comment.meta?.from_name ?? "—"}</span>
        <ArrowRight className="size-3" />
        <span className="text-fg-muted">{comment.meta?.to_name ?? "—"}</span>
        <span className="ml-auto">{formatDateTime(comment.created_at)}</span>
      </li>
    );
  }

  const handleSave = async () => {
    if (editText === null || editText.trim() === "") return;
    if (await onUpdate(editText.trim())) setEditText(null);
  };

  return (
    <li className="group rounded-xl border border-border bg-surface-2 p-3">
      <div className="mb-1.5 flex items-center gap-2 text-xs text-fg-subtle">
        <span>{formatDateTime(comment.created_at)}</span>
        {comment.updated_at !== comment.created_at ? (
          <span>· изменён</span>
        ) : null}
        {editText === null ? (
          <div className="ml-auto flex gap-0.5 opacity-100 transition-opacity md:opacity-0 md:group-hover:opacity-100">
            <Button
              size="icon-sm"
              variant="ghost"
              aria-label="Изменить"
              onClick={() => setEditText(comment.body ?? "")}
            >
              <Pencil />
            </Button>
            <Button
              size="icon-sm"
              variant="ghost"
              aria-label="Удалить"
              onClick={onDelete}
            >
              <Trash2 />
            </Button>
          </div>
        ) : null}
      </div>
      {editText === null ? (
        <p className="text-sm leading-relaxed break-words whitespace-pre-wrap">
          {comment.body}
        </p>
      ) : (
        <div className="flex flex-col gap-2">
          <Textarea
            value={editText}
            onChange={(e) => setEditText(e.target.value)}
            autoFocus
          />
          <div className="flex justify-end gap-2">
            <Button size="sm" variant="ghost" onClick={() => setEditText(null)}>
              Отмена
            </Button>
            <Button
              size="sm"
              variant="primary"
              onClick={() => void handleSave()}
            >
              Сохранить
            </Button>
          </div>
        </div>
      )}
    </li>
  );
}
