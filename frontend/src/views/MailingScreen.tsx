import { MailingEditor } from "@/components/mailing/MailingEditor";
import { StateMessage } from "@/components/ui/StateMessage";
import { useEditorData } from "@/hooks/useEditorData";
import { errorMessage } from "@/lib/api";
import { useMailing } from "@/lib/mailingQueries";

type SavedProps = { id: number };

function SavedMailingScreen({ id }: SavedProps) {
  const mailing = useMailing(id);
  const { error, isReady, retry } = useEditorData([mailing]);

  if (error) {
    return (
      <StateMessage kind="error" text={errorMessage(error)} onRetry={retry} />
    );
  }
  if (!isReady || !mailing.data) return <StateMessage kind="loading" />;
  // another mailing starts a form of its own
  return <MailingEditor key={mailing.data.id} mailing={mailing.data} />;
}

type Props = { id: number | null };

/** A new mailing (id null) or a saved one */
export function MailingScreen({ id }: Props) {
  return id === null ? (
    <MailingEditor mailing={null} />
  ) : (
    <SavedMailingScreen id={id} />
  );
}
