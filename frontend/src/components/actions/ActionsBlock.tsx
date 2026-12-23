import { DropdownMenu } from "radix-ui";
import { Plus } from "lucide-react";
import { Link } from "react-router";
import { useActionProgress } from "@/hooks/useActionProgress";
import { useNow } from "@/hooks/useNow";
import { sortForRecord } from "@/lib/actionBoard";
import { errorMessage } from "@/lib/api";
import { ACTION_TYPE_LABELS } from "@/lib/labels";
import { useActions, type ActionListQuery } from "@/lib/queries";
import { ACTION_TYPES } from "@/lib/types";
import { FormSection } from "../application/FormSection";
import { Button } from "../ui/Button";
import { ActionRow } from "./ActionRow";
import { ActionTypeBadge } from "./ActionTypeBadge";

type Props = {
  /** the list request: by application or by company */
  query: ActionListQuery;
  /** the query string a new action starts with, e.g. "application=5" */
  newParams: string;
};

/** Actions of an application or a company, with a menu to add one */
export function ActionsBlock({ query, newParams }: Props) {
  const actions = useActions(query);
  const now = useNow();
  const { setProgress, pendingId } = useActionProgress();
  const list = sortForRecord(actions.data ?? []);

  return (
    <FormSection
      title={`Задачи · ${list.length}`}
      action={
        <DropdownMenu.Root>
          <DropdownMenu.Trigger asChild>
            <Button size="sm" variant="ghost">
              <Plus />
              Добавить
            </Button>
          </DropdownMenu.Trigger>
          <DropdownMenu.Portal>
            <DropdownMenu.Content
              align="end"
              sideOffset={4}
              className="z-50 min-w-52 animate-pop-in rounded-xl border border-border bg-surface-2 p-1.5 shadow-2xl"
            >
              {ACTION_TYPES.map((type) => (
                <DropdownMenu.Item key={type} asChild>
                  <Link
                    to={`/actions/new?type=${type}&${newParams}`}
                    className="flex items-center gap-2 rounded-lg px-2 py-1.5 text-sm outline-none data-[highlighted]:bg-surface-3"
                  >
                    <ActionTypeBadge type={type} />
                    {ACTION_TYPE_LABELS[type]}
                  </Link>
                </DropdownMenu.Item>
              ))}
            </DropdownMenu.Content>
          </DropdownMenu.Portal>
        </DropdownMenu.Root>
      }
    >
      {!actions.data && actions.error ? (
        <p className="text-sm text-danger">{errorMessage(actions.error)}</p>
      ) : list.length === 0 ? (
        <p className="text-sm text-fg-subtle">
          {actions.data ? "Задач пока нет." : "Загрузка…"}
        </p>
      ) : (
        <ul className="-mx-2 flex flex-col">
          {list.map((action) => (
            <ActionRow
              key={action.id}
              action={action}
              now={now}
              isPending={pendingId === action.id}
              onProgress={(progress) => setProgress(action.id, progress)}
            />
          ))}
        </ul>
      )}
    </FormSection>
  );
}
