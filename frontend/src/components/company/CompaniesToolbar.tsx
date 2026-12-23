import { Plus, SlidersHorizontal } from "lucide-react";
import { Link } from "react-router";
import { useState, type ReactNode } from "react";
import { fieldsOf } from "@/lib/applicationDraft";
import {
  countCompanyFilters,
  EMPTY_COMPANY_FILTERS,
  type CompanyFilters,
} from "@/lib/companyFilters";
import { toggleValue } from "@/lib/filters";
import type { Dictionaries } from "@/lib/types";
import { CustomFieldFilters } from "../filters/CustomFieldFilters";
import { FilterGroup } from "../filters/FilterGroup";
import { SearchInput } from "../filters/SearchInput";
import { Button, buttonVariants } from "../ui/Button";
import { Chip } from "../ui/Chip";
import { Dialog } from "../ui/Dialog";

type Props = {
  filters: CompanyFilters;
  onFiltersChange: (filters: CompanyFilters) => void;
  dictionaries: Dictionaries | undefined;
  countries: string[];
  total: number | null;
  /** the column picker */
  children?: ReactNode;
};

export function CompaniesToolbar({
  filters,
  onFiltersChange,
  dictionaries,
  countries,
  total,
  children,
}: Props) {
  const [isOpen, setIsOpen] = useState(false);
  const activeCount = countCompanyFilters(filters);
  const patch = (part: Partial<CompanyFilters>) =>
    onFiltersChange({ ...filters, ...part });

  return (
    <header className="flex flex-wrap items-center gap-2 border-b border-border px-4 py-3 md:px-6">
      <SearchInput
        value={filters.q}
        onChange={(q) => patch({ q })}
        placeholder="Поиск по компаниям: о компании, контакты, заметки…"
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
          onClick={() => onFiltersChange(EMPTY_COMPANY_FILTERS)}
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
        <Link
          to="/companies/new"
          className={buttonVariants({ variant: "primary" })}
        >
          <Plus />
          <span className="hidden sm:inline">Компания</span>
        </Link>
      </div>

      {dictionaries ? (
        <Dialog
          isOpen={isOpen}
          onOpenChange={setIsOpen}
          title="Фильтры"
          className="sm:max-w-xl"
        >
          <div className="flex flex-col gap-5">
            {countries.length > 0 ? (
              <FilterGroup title="Страна">
                {countries.map((country) => (
                  <Chip
                    key={country}
                    isActive={filters.country.includes(country)}
                    onClick={() =>
                      patch({ country: toggleValue(filters.country, country) })
                    }
                  >
                    {country}
                  </Chip>
                ))}
              </FilterGroup>
            ) : null}
            <CustomFieldFilters
              fields={fieldsOf(dictionaries, "company")}
              value={filters.cf}
              onChange={(cf) => patch({ cf })}
            />
          </div>
          <div className="mt-6 flex justify-between gap-2">
            <Button
              variant="ghost"
              onClick={() =>
                onFiltersChange({ ...EMPTY_COMPANY_FILTERS, q: filters.q })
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
