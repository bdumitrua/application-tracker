import { ArrowDown, ArrowUp } from "lucide-react";
import { Link, useNavigate } from "react-router";
import type { ReactNode } from "react";
import { cn } from "@/lib/cn";
import type { Sort } from "@/lib/filters";
import type { TableColumn } from "@/lib/tableColumns";

type Props<Row, K extends string> = {
  columns: TableColumn<Row, K>[];
  rows: Row[];
  sort: Sort<K>;
  onSortChange: (sort: Sort<K>) => void;
  rowHref: (row: Row) => string;
  /** a custom cell, e.g. a status badge; undefined falls back to the text */
  renderCell?: (column: TableColumn<Row, K>, row: Row) => ReactNode;
};

/** A sortable table of applications or companies; a row opens the record, from the keyboard by the link in its main cell */
export function DataTable<Row extends { id: number }, K extends string>({
  columns,
  rows,
  sort,
  onSortChange,
  rowHref,
  renderCell,
}: Props<Row, K>) {
  const navigate = useNavigate();

  const handleSort = (column: TableColumn<Row, K>) => {
    if (!column.sortKey) return;
    const isSame = sort.key === column.sortKey;
    onSortChange({
      key: column.sortKey,
      dir: isSame && sort.dir === "asc" ? "desc" : "asc",
    });
  };

  const cellContent = (column: TableColumn<Row, K>, row: Row) =>
    renderCell?.(column, row) ??
    column.text(row) ?? <span className="text-fg-subtle">—</span>;

  return (
    <div className="min-h-0 flex-1 overflow-auto">
      <table className="w-full border-separate border-spacing-0 text-sm">
        <thead className="sticky top-0 z-10 bg-bg">
          <tr>
            {columns.map((column) => (
              <th
                key={column.id}
                className="border-b border-border px-3 py-2.5 text-left text-xs font-medium whitespace-nowrap text-fg-subtle first:pl-4 md:first:pl-6"
              >
                {column.sortKey ? (
                  <button
                    type="button"
                    onClick={() => handleSort(column)}
                    className={cn(
                      "inline-flex items-center gap-1 hover:text-fg",
                      sort.key === column.sortKey && "text-fg",
                    )}
                  >
                    {column.label}
                    {sort.key === column.sortKey ? (
                      sort.dir === "asc" ? (
                        <ArrowUp className="size-3" />
                      ) : (
                        <ArrowDown className="size-3" />
                      )
                    ) : null}
                  </button>
                ) : (
                  column.label
                )}
              </th>
            ))}
          </tr>
        </thead>
        <tbody>
          {rows.map((row) => (
            <tr
              key={row.id}
              onClick={() => navigate(rowHref(row))}
              className="cursor-pointer transition-colors hover:bg-surface-2"
            >
              {columns.map((column) => (
                <td
                  key={column.id}
                  className={cn(
                    "max-w-72 truncate border-b border-border/60 px-3 py-2.5 first:pl-4 md:first:pl-6",
                    column.isPrimary ? "font-medium" : "text-fg-muted",
                  )}
                >
                  {column.isPrimary ? (
                    <Link
                      to={rowHref(row)}
                      // the row would open the same record once more
                      onClick={(event) => event.stopPropagation()}
                      className="block truncate rounded outline-none focus-visible:ring-2 focus-visible:ring-accent/60"
                    >
                      {cellContent(column, row)}
                    </Link>
                  ) : (
                    cellContent(column, row)
                  )}
                </td>
              ))}
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}
