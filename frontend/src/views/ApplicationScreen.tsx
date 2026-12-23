import { ApplicationEditor } from "@/components/application/ApplicationEditor";
import { StateMessage } from "@/components/ui/StateMessage";
import { useEditorData } from "@/hooks/useEditorData";
import { errorMessage } from "@/lib/api";
import { draftFromApplication } from "@/lib/applicationDraft";
import { useApplication, useDictionaries } from "@/lib/queries";

type Props = { id: number };

export function ApplicationScreen({ id }: Props) {
  const application = useApplication(id);
  const dictionaries = useDictionaries();
  const { error, isReady, retry } = useEditorData(
    [application],
    [dictionaries],
  );

  if (error) {
    return (
      <StateMessage kind="error" text={errorMessage(error)} onRetry={retry} />
    );
  }
  if (!isReady || !application.data || !dictionaries.data)
    return <StateMessage kind="loading" />;

  return (
    <ApplicationEditor
      // a different record starts a form of its own
      key={application.data.id}
      initial={draftFromApplication(application.data)}
      dictionaries={dictionaries.data}
      application={application.data}
    />
  );
}
