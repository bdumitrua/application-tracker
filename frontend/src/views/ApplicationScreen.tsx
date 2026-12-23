import { ApplicationEditor } from "@/components/application/ApplicationEditor";
import { StateMessage } from "@/components/ui/StateMessage";
import { errorMessage } from "@/lib/api";
import { draftFromApplication } from "@/lib/applicationDraft";
import { useApplication, useDictionaries } from "@/lib/queries";

type Props = { id: number };

export function ApplicationScreen({ id }: Props) {
  const application = useApplication(id);
  const dictionaries = useDictionaries();
  const error = application.error ?? dictionaries.error;

  if (error) {
    return (
      <StateMessage
        kind="error"
        text={errorMessage(error)}
        onRetry={() => {
          void application.refetch();
          void dictionaries.refetch();
        }}
      />
    );
  }
  if (!application.data || !dictionaries.data)
    return <StateMessage kind="loading" />;

  return (
    <ApplicationEditor
      // the form reads its initial draft once: a different record remounts it
      key={application.data.id}
      initial={draftFromApplication(application.data)}
      dictionaries={dictionaries.data}
      application={application.data}
    />
  );
}
