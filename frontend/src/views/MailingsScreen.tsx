import { Plus } from "lucide-react";
import { Link } from "react-router";
import { MailingRow } from "@/components/mailing/MailingRow";
import { TelegramAccountNotice } from "@/components/mailing/TelegramAccountNotice";
import { buttonVariants } from "@/components/ui/Button";
import { StateMessage } from "@/components/ui/StateMessage";
import { errorMessage } from "@/lib/api";
import { blockingError } from "@/lib/loadState";
import { splitMailings } from "@/lib/mailingDraft";
import { useMailings } from "@/lib/mailingQueries";

const ROW_CLASS =
  "flex items-center gap-3 rounded-xl border border-border bg-surface px-3 py-2.5";

/** Mailings newest first, the archive collapsed below (MAIL-27) */
export function MailingsScreen() {
  const mailings = useMailings();

  const error = blockingError(mailings);
  if (error) {
    return (
      <StateMessage
        kind="error"
        text={errorMessage(error)}
        onRetry={() => void mailings.refetch()}
      />
    );
  }
  if (!mailings.data) return <StateMessage kind="loading" />;
  const { current, archived } = splitMailings(mailings.data);

  return (
    <div className="mx-auto flex w-full max-w-3xl flex-col gap-5 px-4 py-5 md:px-6 md:py-8">
      <div className="flex items-start justify-between gap-3">
        <div>
          <h1 className="text-lg font-semibold md:text-xl">Рассылки</h1>
          <p className="mt-1 text-sm text-fg-muted">
            Резюме в каналы и чаты Telegram по расписанию, от вашего аккаунта.
          </p>
        </div>
        <Link
          to="/mailings/new"
          className={buttonVariants({ variant: "primary" })}
        >
          <Plus />
          Рассылка
        </Link>
      </div>
      <TelegramAccountNotice />
      {current.length > 0 ? (
        <ul className="flex flex-col gap-1.5">
          {current.map((mailing) => (
            <li key={mailing.id} className={ROW_CLASS}>
              <MailingRow mailing={mailing} />
            </li>
          ))}
        </ul>
      ) : (
        <p className="text-sm text-fg-subtle">Рассылок пока нет.</p>
      )}
      {archived.length > 0 ? (
        <details>
          <summary className="cursor-pointer text-sm text-fg-muted hover:text-fg">
            Архив ({archived.length})
          </summary>
          <ul className="mt-2 flex flex-col gap-1.5">
            {archived.map((mailing) => (
              <li key={mailing.id} className={ROW_CLASS}>
                <MailingRow mailing={mailing} />
              </li>
            ))}
          </ul>
        </details>
      ) : null}
    </div>
  );
}
