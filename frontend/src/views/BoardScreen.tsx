import { KanbanBoard } from "@/components/board/KanbanBoard";
import { ListToolbar } from "@/components/filters/ListToolbar";
import { StateMessage } from "@/components/ui/StateMessage";
import { useListParams } from "@/hooks/useListParams";
import { APPLICATION_LIST } from "@/lib/filters";
import { errorMessage } from "@/lib/api";
import { blockingError } from "@/lib/loadState";
import { useApplications, useDictionaries } from "@/lib/queries";

export function BoardScreen() {
  const { filters, setFilters, queryString } = useListParams(APPLICATION_LIST);
  const dictionaries = useDictionaries();
  // the board always shows the column order, whatever the table sort is
  const applications = useApplications(filters, { key: "stage", dir: "asc" });
  const error = blockingError(dictionaries, applications);

  return (
    <div className="flex h-[calc(100dvh-4rem)] min-h-0 flex-col md:h-dvh">
      <ListToolbar
        view="board"
        filters={filters}
        onFiltersChange={setFilters}
        dictionaries={dictionaries.data}
        queryString={queryString}
        total={applications.data?.length ?? null}
      />
      {error ? (
        <StateMessage
          kind="error"
          text={errorMessage(error)}
          onRetry={() => {
            void dictionaries.refetch();
            void applications.refetch();
          }}
        />
      ) : dictionaries.data && applications.data ? (
        <KanbanBoard
          dictionaries={dictionaries.data}
          applications={applications.data}
          shownStatusIds={filters.stage}
        />
      ) : (
        <StateMessage kind="loading" />
      )}
    </div>
  );
}
