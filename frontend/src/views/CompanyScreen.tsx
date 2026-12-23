import { CompanyEditor } from "@/components/company/CompanyEditor";
import { StateMessage } from "@/components/ui/StateMessage";
import { useEditorData } from "@/hooks/useEditorData";
import { errorMessage } from "@/lib/api";
import { draftFromCompany } from "@/lib/companyDraft";
import { useCompany, useCompanyOptions, useDictionaries } from "@/lib/queries";

type Props = { id: number };

export function CompanyScreen({ id }: Props) {
  const company = useCompany(id);
  const dictionaries = useDictionaries();
  const options = useCompanyOptions();
  const { error, isReady, retry } = useEditorData([company], [dictionaries]);

  if (error) {
    return (
      <StateMessage kind="error" text={errorMessage(error)} onRetry={retry} />
    );
  }
  if (!isReady || !company.data || !dictionaries.data)
    return <StateMessage kind="loading" />;

  return (
    <CompanyEditor
      // a different record starts a form of its own
      key={company.data.id}
      initial={draftFromCompany(company.data)}
      dictionaries={dictionaries.data}
      countries={options.data?.countries ?? []}
      company={company.data}
    />
  );
}
