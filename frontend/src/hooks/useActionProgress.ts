import { errorMessage } from "@/lib/api";
import { formatDate } from "@/lib/format";
import { useSetActionProgress } from "@/lib/queries";
import { toast } from "@/lib/toast";
import type { ActionProgress } from "@/lib/types";

/** Changes the progress of an action and tells about the next repeat it created */
export function useActionProgress() {
  const mutation = useSetActionProgress();

  const setProgress = (id: number, progress: ActionProgress) => {
    // mutate() would report only the last of quick calls, and none after the page is left
    void mutation.mutateAsync({ id, progress }).then(
      ({ next }) => {
        if (next) {
          toast.success(
            `Создано следующее повторение: ${formatDate(next.date) ?? "без даты"}`,
          );
        } else if (progress === "done") {
          toast.success("Выполнено");
        }
      },
      (error: unknown) => toast.error(errorMessage(error)),
    );
  };

  return {
    setProgress,
    pendingId: mutation.isPending ? mutation.variables.id : null,
  };
}
