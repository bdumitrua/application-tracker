import { MailingEditor } from "@/components/mailing/MailingEditor";
import { StateMessage } from "@/components/ui/StateMessage";
import { errorMessage } from "@/lib/api";
import { useMailing } from "@/lib/mailingQueries";

type SavedProps = { id: number };

function SavedMailingScreen({ id }: SavedProps) {
  const mailing = useMailing(id);

  if (mailing.error) {
    return (
      <StateMessage
        kind="error"
        text={errorMessage(mailing.error)}
        onRetry={() => void mailing.refetch()}
      />
    );
  }
  if (!mailing.data) return <StateMessage kind="loading" />;
  // the form reads its draft once: another mailing remounts it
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
