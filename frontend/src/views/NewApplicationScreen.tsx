import { useSearchParams } from "react-router";
import { ApplicationEditor } from "@/components/application/ApplicationEditor";
import { CompanyStep } from "@/components/application/CompanyStep";
import { StateMessage } from "@/components/ui/StateMessage";
import { errorMessage } from "@/lib/api";
import { newDraft } from "@/lib/applicationDraft";
import { todayIso } from "@/lib/format";
import { blockingError } from "@/lib/loadState";
import { useDictionaries } from "@/lib/queries";

/** Two steps: ?company= is missing — pick the company; set — the application */
export function NewApplicationScreen() {
  const [params] = useSearchParams();
  const dictionaries = useDictionaries();
  const stage = Number(params.get("stage")) || null;
  const companyId = Number(params.get("company")) || null;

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

  if (companyId === null) {
    return <CompanyStep dictionaries={dictionaries.data} stageId={stage} />;
  }
  return (
    <ApplicationEditor
      key={`${companyId}-${stage ?? "new"}`}
      initial={newDraft(dictionaries.data, companyId, stage, todayIso())}
      dictionaries={dictionaries.data}
      application={null}
    />
  );
}
