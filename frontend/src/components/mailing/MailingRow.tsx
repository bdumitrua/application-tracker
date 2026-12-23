import { Link } from "react-router";
import { formatDateTime, pluralize } from "@/lib/format";
import { MAILING_STATUS_COLORS, MAILING_STATUS_LABELS } from "@/lib/labels";
import type { MailingListItem } from "@/lib/types";
import { StatusPill } from "./StatusPill";

type Props = { mailing: MailingListItem };

/** Name linking to the card, status, chats and the next send */
export function MailingRow({ mailing }: Props) {
  const count = mailing.chats_count;
  return (
    <>
      <Link
        to={`/mailings/${mailing.id}`}
        className="min-w-0 flex-1 truncate text-sm font-medium hover:text-accent hover:underline"
      >
        {mailing.name}
      </Link>
      <span className="hidden shrink-0 text-xs text-fg-subtle sm:inline">
        {mailing.next_send_at
          ? `Следующая ${formatDateTime(mailing.next_send_at)}`
          : null}
      </span>
      <span className="w-16 shrink-0 text-right text-xs text-fg-subtle">
        {count} {pluralize(count, "чат", "чата", "чатов")}
      </span>
      <StatusPill
        color={MAILING_STATUS_COLORS[mailing.status]}
        label={MAILING_STATUS_LABELS[mailing.status]}
      />
    </>
  );
}
