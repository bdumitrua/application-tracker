import { Link } from "react-router";
import { KanbanSquare, SlidersHorizontal, Table2 } from "lucide-react";
import { useState, type ReactNode } from "react";
import { cn } from "@/lib/cn";
import { countActiveFilters, EMPTY_FILTERS, type Filters } from "@/lib/filters";
import type { Dictionaries } from "@/lib/types";
import { Button } from "../ui/Button";
import { Dialog } from "../ui/Dialog";
import { FilterFields } from "./FilterFields";
import { SearchInput } from "./SearchInput";

type Props = {
  view: "board" | "table";
  filters: Filters;
  onFiltersChange: (filters: Filters) => void;
  dictionaries: Dictionaries | undefined;
  queryString: string;
  total: number | null;
  /** extra controls on the right, e.g. column picker */
  children?: ReactNode;
};

export function ListToolbar({
  view,
  filters,
  onFiltersChange,
  dictionaries,
  queryString,
  total,
  children,
}: Props) {
  const [isOpen, setIsOpen] = useState(false);
  const activeCount = countActiveFilters(filters);
  const suffix = queryString ? `?${queryString}` : "";

  return (
    <header className="flex flex-wrap items-center gap-2 border-b border-border px-4 py-3 md:px-6">
      <SearchInput
        value={filters.q}
        onChange={(q) => onFiltersChange({ ...filters, q })}
      />
      <Button
        variant={activeCount > 0 ? "primary" : "secondary"}
        onClick={() => setIsOpen(true)}
        disabled={!dictionaries}
      >
        <SlidersHorizontal />
        <span className="hidden sm:inline">Фильтры</span>
        {activeCount > 0 ? (
          <span className="rounded-full bg-accent-fg/20 px-1.5 text-xs">
            {activeCount}
          </span>
        ) : null}
      </Button>
      {activeCount > 0 || filters.q ? (
        <Button
          variant="ghost"
          size="sm"
          onClick={() => onFiltersChange(EMPTY_FILTERS)}
        >
          Сбросить
        </Button>
      ) : null}
      {total !== null ? (
        <span className="hidden text-sm text-fg-subtle lg:inline">
          {total} шт.
        </span>
      ) : null}

      <div className="ml-auto flex items-center gap-2">
        {children}
        <div className="flex rounded-lg border border-border bg-surface-2 p-0.5">
          {(["board", "table"] as const).map((mode) => {
            const Icon = mode === "board" ? KanbanSquare : Table2;
            return (
              <Link
                key={mode}
                to={`/${mode}${suffix}`}
                aria-label={mode === "board" ? "Доска" : "Таблица"}
                className={cn(
                  "flex h-7 items-center rounded-md px-2.5 transition-colors",
                  view === mode
                    ? "bg-surface-3 text-fg"
                    : "text-fg-subtle hover:text-fg",
                )}
              >
                <Icon className="size-4" />
              </Link>
            );
          })}
        </div>
      </div>

      {dictionaries ? (
        <Dialog
          isOpen={isOpen}
          onOpenChange={setIsOpen}
          title="Фильтры"
          className="sm:max-w-xl"
        >
          <FilterFields
            filters={filters}
            onChange={onFiltersChange}
            dictionaries={dictionaries}
          />
          <div className="mt-6 flex justify-between gap-2">
            <Button
              variant="ghost"
              onClick={() =>
                onFiltersChange({ ...EMPTY_FILTERS, q: filters.q })
              }
            >
              Сбросить фильтры
            </Button>
            <Button variant="primary" onClick={() => setIsOpen(false)}>
              Готово
            </Button>
          </div>
        </Dialog>
      ) : null}
    </header>
  );
}
