import { ActionEditor } from "@/components/actions/ActionEditor";
import { StateMessage } from "@/components/ui/StateMessage";
import { useEditorData } from "@/hooks/useEditorData";
import { draftFromAction } from "@/lib/actionDraft";
import { errorMessage } from "@/lib/api";
import { useAction, useDictionaries, useSettings } from "@/lib/queries";

type Props = { id: number };

export function ActionScreen({ id }: Props) {
  const action = useAction(id);
  const dictionaries = useDictionaries();
  const settings = useSettings();
  const { error, isReady, retry } = useEditorData(
    [action],
    [dictionaries, settings],
  );

  if (error) {
    return (
      <StateMessage kind="error" text={errorMessage(error)} onRetry={retry} />
    );
  }
  if (!isReady || !action.data || !dictionaries.data || !settings.data) {
    return <StateMessage kind="loading" />;
  }

  return (
    <ActionEditor
      // a different record starts a form of its own
      key={action.data.id}
      initial={draftFromAction(action.data)}
      dictionaries={dictionaries.data}
      settings={settings.data}
      action={action.data}
    />
  );
}
