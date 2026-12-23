import { useSearchParams } from "react-router";
import { ActionEditor } from "@/components/actions/ActionEditor";
import { StateMessage } from "@/components/ui/StateMessage";
import { useEditorData } from "@/hooks/useEditorData";
import { newActionDraft } from "@/lib/actionDraft";
import { errorMessage } from "@/lib/api";
import { EMPTY_FILTERS } from "@/lib/filters";
import {
  useApplications,
  useCompanyOptions,
  useDictionaries,
  useSettings,
} from "@/lib/queries";
import { ACTION_TYPES, type ActionType } from "@/lib/types";

function parseType(value: string | null): ActionType {
  return ACTION_TYPES.find((type) => type === value) ?? "interview";
}

/** ?type=&application=&company=&date=&time= prefill the form */
export function NewActionScreen() {
  const [params] = useSearchParams();
  const dictionaries = useDictionaries();
  const settings = useSettings();
  const companies = useCompanyOptions();
  const applications = useApplications(EMPTY_FILTERS, {
    key: "updated_at",
    dir: "desc",
  });
  const applicationId = Number(params.get("application")) || null;
  // the form binds to a record that may have been added a moment ago
  const { error, isReady, retry } = useEditorData(
    [applications, companies],
    [dictionaries, settings],
  );

  if (error) {
    return (
      <StateMessage kind="error" text={errorMessage(error)} onRetry={retry} />
    );
  }
  if (
    !isReady ||
    !dictionaries.data ||
    !settings.data ||
    !companies.data ||
    !applications.data
  ) {
    return <StateMessage kind="loading" />;
  }

  const application = applications.data.find((a) => a.id === applicationId);
  const companyId =
    application?.company.id ?? (Number(params.get("company")) || null);
  const companyName =
    companies.data.companies.find((c) => c.id === companyId)?.name ?? null;
  const initial = newActionDraft(
    {
      type: parseType(params.get("type")),
      applicationId: application?.id ?? null,
      companyId,
      companyName,
      date: params.get("date") || null,
      time: params.get("time") || null,
    },
    dictionaries.data,
    settings.data,
  );

  return (
    <ActionEditor
      key={params.toString()}
      initial={initial}
      dictionaries={dictionaries.data}
      settings={settings.data}
      action={null}
    />
  );
}
