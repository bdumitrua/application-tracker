import { Link } from "react-router";
import { ListToolbar } from "@/components/filters/ListToolbar";
import { DataTable } from "@/components/table/DataTable";
import { ColumnPicker } from "@/components/table/ColumnPicker";
import { buttonVariants } from "@/components/ui/Button";
import { StageBadge } from "@/components/ui/StageBadge";
import { StateMessage } from "@/components/ui/StateMessage";
import { useListParams } from "@/hooks/useListParams";
import { APPLICATION_LIST } from "@/lib/filters";
import { useStoredState } from "@/hooks/useStoredState";
import { errorMessage } from "@/lib/api";
import { blockingError } from "@/lib/loadState";
import { useApplications, useDictionaries } from "@/lib/queries";
import { buildColumns, DEFAULT_COLUMNS } from "@/lib/tableColumns";

export function TableScreen() {
  const { filters, sort, setFilters, setSort, queryString } =
    useListParams(APPLICATION_LIST);
  const dictionaries = useDictionaries();
  const applications = useApplications(filters, sort);
  const [visible, setVisible] = useStoredState(
    "table-columns",
    DEFAULT_COLUMNS,
  );
  const error = blockingError(dictionaries, applications);
  const allColumns = dictionaries.data ? buildColumns(dictionaries.data) : [];
  const columns = allColumns.filter((column) => visible.includes(column.id));

  const renderBody = () => {
    if (error) {
      return (
        <StateMessage
          kind="error"
          text={errorMessage(error)}
          onRetry={() => {
            void dictionaries.refetch();
            void applications.refetch();
          }}
        />
      );
    }
    if (!dictionaries.data || !applications.data)
      return <StateMessage kind="loading" />;
    const { statuses } = dictionaries.data;
    if (applications.data.length === 0) {
      const isFiltered = queryString !== "";
      return (
        <StateMessage
          kind="empty"
          text={isFiltered ? "Ничего не найдено" : "Откликов пока нет"}
          action={
            isFiltered ? null : (
              <Link
                to="/applications/new"
                className={buttonVariants({ variant: "primary" })}
              >
                Добавить отклик
              </Link>
            )
          }
        />
      );
    }
    return (
      <DataTable
        columns={columns}
        rows={applications.data}
        sort={sort}
        onSortChange={setSort}
        rowHref={(row) => `/applications/${row.id}`}
        renderCell={(column, row) =>
          column.kind === "status" ? (
            <StageBadge status={statuses.find((s) => s.id === row.status_id)} />
          ) : undefined
        }
      />
    );
  };

  return (
    <div className="flex h-[calc(100dvh-4rem)] min-h-0 flex-col md:h-dvh">
      <ListToolbar
        view="table"
        filters={filters}
        onFiltersChange={setFilters}
        dictionaries={dictionaries.data}
        queryString={queryString}
        total={applications.data?.length ?? null}
      >
        <ColumnPicker
          columns={allColumns}
          visible={visible}
          onChange={setVisible}
        />
      </ListToolbar>
      {renderBody()}
    </div>
  );
}
