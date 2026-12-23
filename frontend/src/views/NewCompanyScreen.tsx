import { CompanyEditor } from "@/components/company/CompanyEditor";
import { StateMessage } from "@/components/ui/StateMessage";
import { errorMessage } from "@/lib/api";
import { newCompanyDraft } from "@/lib/companyDraft";
import { blockingError } from "@/lib/loadState";
import { useCompanyOptions, useDictionaries } from "@/lib/queries";

export function NewCompanyScreen() {
  const dictionaries = useDictionaries();
  const options = useCompanyOptions();

  const error = blockingError(dictionaries);
  if (error) {
    return (
      <StateMessage
        kind="error"
        text={errorMessage(error)}
        onRetry={() => void dictionaries.refetch()}
      />
    );
  }
  if (!dictionaries.data) return <StateMessage kind="loading" />;

  return (
    <CompanyEditor
      initial={newCompanyDraft(dictionaries.data, "")}
      dictionaries={dictionaries.data}
      countries={options.data?.countries ?? []}
      company={null}
    />
  );
}
