import { SendHorizontal } from "lucide-react";
import { useState } from "react";
import { useUnsavedMark } from "@/hooks/useUnsavedMark";
import { errorMessage } from "@/lib/api";
import { toast } from "@/lib/toast";
import { useCommentMutations, type CommentOwner } from "@/lib/queries";
import { singleFlight } from "@/lib/singleFlight";
import type { Comment } from "@/lib/types";
import { Button } from "../ui/Button";
import { ConfirmDialog } from "../ui/ConfirmDialog";
import { Textarea } from "../ui/Textarea";
import { CommentItem } from "./CommentItem";
import { FormSection } from "./FormSection";

type Props = { owner: CommentOwner; comments: Comment[] };

/** Timeline of a record: comments, and status changes of an application */
export function CommentsPanel({ owner, comments }: Props) {
  const [text, setText] = useState("");
  const [deleteId, setDeleteId] = useState<number | null>(null);
  const [sendOnce] = useState(singleFlight);
  const { add, update, remove } = useCommentMutations(owner);
  const onError = (error: unknown) => toast.error(errorMessage(error));
  useUnsavedMark(text.trim() !== "");

  const handleAdd = () => {
    const body = text.trim();
    if (body === "") return;
    void sendOnce(() => add.mutateAsync(body).then(() => setText(""), onError));
  };

  return (
    <FormSection title="Ход событий">
      <div className="mb-4 flex flex-col gap-2">
        <Textarea
          value={text}
          onChange={(e) => setText(e.target.value)}
          placeholder="Что произошло? Ctrl+Enter — добавить"
          className="min-h-16"
          onKeyDown={(e) => {
            if (e.key === "Enter" && (e.metaKey || e.ctrlKey)) handleAdd();
          }}
        />
        <Button
          variant="primary"
          size="sm"
          className="self-end"
          disabled={text.trim() === "" || add.isPending}
          onClick={handleAdd}
        >
          <SendHorizontal />
          Добавить
        </Button>
      </div>
      {comments.length === 0 ? (
        <p className="text-sm text-fg-subtle">
          {owner.kind === "application"
            ? "Пока пусто. Смена статуса тоже попадёт сюда."
            : "Пока пусто."}
        </p>
      ) : (
        <ul className="flex flex-col gap-2">
          {comments.map((comment) => (
            <CommentItem
              key={comment.id}
              comment={comment}
              onUpdate={(body) =>
                update.mutateAsync({ id: comment.id, body }).then(
                  () => true,
                  (error: unknown) => {
                    onError(error);
                    return false;
                  },
                )
              }
              onDelete={() => setDeleteId(comment.id)}
            />
          ))}
        </ul>
      )}
      <ConfirmDialog
        isOpen={deleteId !== null}
        onOpenChange={(isOpen) => !isOpen && setDeleteId(null)}
        title="Удалить комментарий?"
        description="Его нельзя будет восстановить."
        isPending={remove.isPending}
        onConfirm={() =>
          deleteId !== null &&
          remove.mutate(deleteId, {
            onSuccess: () => setDeleteId(null),
            onError,
          })
        }
      />
    </FormSection>
  );
}
