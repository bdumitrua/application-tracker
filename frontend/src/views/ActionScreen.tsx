import { ActionEditor } from "@/components/actions/ActionEditor";
import { StateMessage } from "@/components/ui/StateMessage";
import { draftFromAction } from "@/lib/actionDraft";
import { errorMessage } from "@/lib/api";
import { useAction, useDictionaries, useSettings } from "@/lib/queries";

type Props = { id: number };

export function ActionScreen({ id }: Props) {
  const action = useAction(id);
  const dictionaries = useDictionaries();
  const settings = useSettings();
  const error = action.error ?? dictionaries.error ?? settings.error;

  if (error) {
    return (
      <StateMessage
        kind="error"
        text={errorMessage(error)}
        onRetry={() => {
          void action.refetch();
          void dictionaries.refetch();
          void settings.refetch();
        }}
      />
    );
  }
  if (!action.data || !dictionaries.data || !settings.data) {
    return <StateMessage kind="loading" />;
  }

  return (
    <ActionEditor
      // the form reads its initial draft once: a different record remounts it
      key={action.data.id}
      initial={draftFromAction(action.data)}
      dictionaries={dictionaries.data}
      settings={settings.data}
      action={action.data}
    />
  );
}
