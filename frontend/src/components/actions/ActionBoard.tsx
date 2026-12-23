import { useActionProgress } from "@/hooks/useActionProgress";
import { BOARD_COLUMNS, groupByColumn } from "@/lib/actionBoard";
import type { Action } from "@/lib/types";
import { ActionCard } from "./ActionCard";
import { ActionColumn } from "./ActionColumn";

type Props = { actions: Action[]; now: Date };

/** Open actions in columns by due date; dates change only in the editor */
export function ActionBoard({ actions, now }: Props) {
  const groups = groupByColumn(actions, now);
  const { setProgress, pendingId } = useActionProgress();

  return (
    <div className="flex min-h-0 flex-1 snap-x snap-mandatory gap-3 overflow-x-auto p-3 md:snap-none md:p-4">
      {BOARD_COLUMNS.map((column) => (
        <ActionColumn
          key={column.key}
          title={column.title}
          count={groups[column.key].length}
          isDanger={column.key === "overdue"}
        >
          {groups[column.key].map((action) => (
            <ActionCard
              key={action.id}
              action={action}
              now={now}
              isOverdue={column.key === "overdue"}
              isPending={pendingId === action.id}
              onDone={() => setProgress(action.id, "done")}
            />
          ))}
        </ActionColumn>
      ))}
    </div>
  );
}
