import { CompanyEditor } from "@/components/company/CompanyEditor";
import { StateMessage } from "@/components/ui/StateMessage";
import { errorMessage } from "@/lib/api";
import { draftFromCompany } from "@/lib/companyDraft";
import { useCompany, useCompanyOptions, useDictionaries } from "@/lib/queries";

type Props = { id: number };

export function CompanyScreen({ id }: Props) {
  const company = useCompany(id);
  const dictionaries = useDictionaries();
  const options = useCompanyOptions();
  const error = company.error ?? dictionaries.error;

  if (error) {
    return (
      <StateMessage
        kind="error"
        text={errorMessage(error)}
        onRetry={() => {
          void company.refetch();
          void dictionaries.refetch();
        }}
      />
    );
  }
  if (!company.data || !dictionaries.data)
    return <StateMessage kind="loading" />;

  return (
    <CompanyEditor
      // the form reads its initial draft once: a different record remounts it
      key={company.data.id}
      initial={draftFromCompany(company.data)}
      dictionaries={dictionaries.data}
      countries={options.data?.countries ?? []}
      company={company.data}
    />
  );
}
