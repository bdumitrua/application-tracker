import { ChevronLeft, ChevronRight } from "lucide-react";
import { useState } from "react";
import { errorMessage } from "@/lib/api";
import { blockingError } from "@/lib/loadState";
import { useMailingSends } from "@/lib/mailingQueries";
import { FormSection } from "../application/FormSection";
import { Button } from "../ui/Button";
import { StateMessage } from "../ui/StateMessage";
import { MailingSendRow } from "./MailingSendRow";

type Props = { mailingId: number };

/** MAIL-25: every planned send with its outcome, newest first */
export function MailingLog({ mailingId }: Props) {
  const [page, setPage] = useState(1);
  const sends = useMailingSends(mailingId, page);
  const error = blockingError(sends);
  const meta = sends.data?.meta;

  const pager =
    meta && meta.last_page > 1 ? (
      <span className="flex items-center gap-1 text-xs text-fg-subtle tabular-nums">
        <Button
          variant="ghost"
          size="icon-sm"
          aria-label="Новее"
          disabled={page <= 1}
          onClick={() => setPage(page - 1)}
        >
          <ChevronLeft />
        </Button>
        {meta.current_page} из {meta.last_page}
        <Button
          variant="ghost"
          size="icon-sm"
          aria-label="Старее"
          disabled={page >= meta.last_page}
          onClick={() => setPage(page + 1)}
        >
          <ChevronRight />
        </Button>
      </span>
    ) : null;

  return (
    <FormSection title="Журнал" action={pager}>
      {error ? (
        <StateMessage
          kind="error"
          text={errorMessage(error)}
          onRetry={() => void sends.refetch()}
        />
      ) : !sends.data ? (
        <StateMessage kind="loading" />
      ) : sends.data.data.length === 0 ? (
        <p className="text-sm text-fg-subtle">Отправок пока не было.</p>
      ) : (
        <ul className="flex flex-col gap-2">
          {sends.data.data.map((send) => (
            <MailingSendRow key={send.id} send={send} />
          ))}
        </ul>
      )}
    </FormSection>
  );
}
