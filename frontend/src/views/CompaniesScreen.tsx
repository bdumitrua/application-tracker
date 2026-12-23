import { Link } from "react-router";
import { CompaniesToolbar } from "@/components/company/CompaniesToolbar";
import { CompanyNameCell } from "@/components/company/CompanyNameCell";
import { ColumnPicker } from "@/components/table/ColumnPicker";
import { DataTable } from "@/components/table/DataTable";
import { buttonVariants } from "@/components/ui/Button";
import { StateMessage } from "@/components/ui/StateMessage";
import { useListParams } from "@/hooks/useListParams";
import { useStoredState } from "@/hooks/useStoredState";
import { errorMessage } from "@/lib/api";
import { COMPANY_LIST } from "@/lib/companyFilters";
import { blockingError } from "@/lib/loadState";
import {
  useCompanies,
  useCompanyOptions,
  useDictionaries,
} from "@/lib/queries";
import {
  buildCompanyColumns,
  DEFAULT_COMPANY_COLUMNS,
} from "@/lib/tableColumns";
export function CompaniesScreen() {
  const { filters, sort, setFilters, setSort, queryString } =
    useListParams(COMPANY_LIST);
  const dictionaries = useDictionaries();
  const options = useCompanyOptions();
  const companies = useCompanies(filters, sort);
  const [visible, setVisible] = useStoredState(
    "company-columns",
    DEFAULT_COMPANY_COLUMNS,
  );
  const error = blockingError(dictionaries, companies);
  const allColumns = dictionaries.data
    ? buildCompanyColumns(dictionaries.data)
    : [];
  const columns = allColumns.filter((column) => visible.includes(column.id));

  const renderBody = () => {
    if (error) {
      return (
        <StateMessage
          kind="error"
          text={errorMessage(error)}
          onRetry={() => {
            void dictionaries.refetch();
            void companies.refetch();
          }}
        />
      );
    }
    if (!dictionaries.data || !companies.data)
      return <StateMessage kind="loading" />;
    if (companies.data.length === 0) {
      const isFiltered = queryString !== "";
      return (
        <StateMessage
          kind="empty"
          text={isFiltered ? "Ничего не найдено" : "Компаний пока нет"}
          action={
            isFiltered ? null : (
              <Link
                to="/companies/new"
                className={buttonVariants({ variant: "primary" })}
              >
                Добавить компанию
              </Link>
            )
          }
        />
      );
    }
    return (
      <DataTable
        columns={columns}
        rows={companies.data}
        sort={sort}
        onSortChange={setSort}
        rowHref={(row) => `/companies/${row.id}`}
        renderCell={(column, row) =>
          column.isPrimary ? <CompanyNameCell company={row} /> : undefined
        }
      />
    );
  };

  return (
    <div className="flex h-[calc(100dvh-4rem)] min-h-0 flex-col md:h-dvh">
      <CompaniesToolbar
        filters={filters}
        onFiltersChange={setFilters}
        dictionaries={dictionaries.data}
        countries={options.data?.countries ?? []}
        total={companies.data?.length ?? null}
      >
        <ColumnPicker
          columns={allColumns}
          visible={visible}
          onChange={setVisible}
        />
      </CompaniesToolbar>
      {renderBody()}
    </div>
  );
}
