import { ExternalLink } from "lucide-react";
import { formatDateTime, safeHref } from "@/lib/format";
import {
  MAILING_FORMAT_LABELS,
  MAILING_SEND_STATUS_COLORS,
  MAILING_SEND_STATUS_LABELS,
} from "@/lib/labels";
import type { MailingSend } from "@/lib/types";
import { StatusPill } from "./StatusPill";

type Props = { send: MailingSend };

/** One log row: when, where, the outcome, and what was sent */
export function MailingSendRow({ send }: Props) {
  const at = send.sent_at ?? send.planned_at;
  const link = safeHref(send.link);

  return (
    <li className="rounded-lg border border-border px-3 py-2 text-sm">
      <div className="flex flex-wrap items-center gap-x-3 gap-y-1">
        <time dateTime={at} className="text-xs text-fg-subtle tabular-nums">
          {formatDateTime(at)}
        </time>
        <span className="min-w-0 flex-1 font-medium wrap-anywhere">
          {send.chat_title}
          {send.topic_title ? ` / ${send.topic_title}` : ""}
        </span>
        {link ? (
          <a
            href={link}
            target="_blank"
            rel="noopener noreferrer"
            className="inline-flex items-center gap-1 text-xs text-accent hover:underline"
          >
            Пост <ExternalLink className="size-3" />
          </a>
        ) : null}
        <StatusPill
          color={MAILING_SEND_STATUS_COLORS[send.status]}
          label={MAILING_SEND_STATUS_LABELS[send.status]}
        />
      </div>
      {send.reason ? <p className="mt-1 text-fg-muted">{send.reason}</p> : null}
      {send.warning ? (
        <p className="mt-1 text-status-amber">{send.warning}</p>
      ) : null}
      <details className="mt-1">
        <summary className="cursor-pointer text-xs text-fg-subtle hover:text-fg">
          Что отправлялось
        </summary>
        <div className="mt-2 flex flex-col gap-2">
          {send.text ? (
            <pre className="rounded-lg bg-surface-2 p-2 font-mono text-xs wrap-anywhere whitespace-pre-wrap">
              {send.text}
            </pre>
          ) : null}
          <p className="text-xs text-fg-subtle">
            {MAILING_FORMAT_LABELS[send.format]}
            {send.file_names.length > 0
              ? ` · файлы: ${send.file_names.join(", ")}`
              : ""}
          </p>
        </div>
      </details>
    </li>
  );
}
