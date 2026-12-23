import { X } from "lucide-react";
import { formatDateTime } from "@/lib/format";
import type { MailingChat, MailingChatInput, Schedule } from "@/lib/types";
import { Button } from "../ui/Button";
import { Chip } from "../ui/Chip";
import { ScheduleFields } from "./ScheduleFields";

type Props = {
  chat: MailingChatInput;
  /** the saved chat: its state from the server; none for a chat not saved yet */
  server: MailingChat | undefined;
  mailingSchedule: Schedule;
  error?: string;
  onChange: (patch: Partial<MailingChatInput>) => void;
  onRemove: () => void;
};

const TYPE_LABELS: Record<MailingChatInput["type"], string> = {
  channel: "Канал",
  group: "Группа",
  forum: "Форум",
};

/** One chat: own schedule, deleting the previous post, pause (MAIL-11, MAIL-23) */
export function MailingChatRow({
  chat,
  server,
  mailingSchedule,
  error,
  onChange,
  onRemove,
}: Props) {
  const isErrorPause =
    chat.paused && server?.paused && server.paused_reason === "errors";
  const state = isErrorPause
    ? `Пауза после ошибок (${server.consecutive_errors} подряд)`
    : chat.paused
      ? "На паузе"
      : server?.next_send_at
        ? `Следующая ${formatDateTime(server.next_send_at)}`
        : null;

  return (
    <li className="flex flex-col gap-3 rounded-xl border border-border p-3">
      <div className="flex items-start gap-2">
        <div className="min-w-0 flex-1">
          <p className="text-sm font-medium wrap-anywhere">
            {chat.title}
            {chat.topic_title ? ` / ${chat.topic_title}` : ""}
          </p>
          <p className="text-xs text-fg-subtle">
            {TYPE_LABELS[chat.type]}
            {chat.username ? ` · @${chat.username}` : ""}
            {server?.last_sent_at
              ? ` · последняя ${formatDateTime(server.last_sent_at)}`
              : ""}
          </p>
          {state ? (
            <p
              className={
                isErrorPause
                  ? "mt-0.5 text-xs text-danger"
                  : "mt-0.5 text-xs text-fg-muted"
              }
            >
              {state}
            </p>
          ) : null}
        </div>
        <Button
          variant="ghost"
          size="icon-sm"
          aria-label={`Убрать «${chat.title}» из рассылки`}
          onClick={onRemove}
        >
          <X />
        </Button>
      </div>
      <div className="flex flex-wrap gap-1.5">
        <Chip
          isActive={chat.own_schedule !== null}
          onClick={() =>
            onChange({
              own_schedule: chat.own_schedule ? null : mailingSchedule,
            })
          }
        >
          Своё расписание
        </Chip>
        <Chip
          isActive={chat.delete_previous}
          onClick={() => onChange({ delete_previous: !chat.delete_previous })}
        >
          Удалять предыдущий пост
        </Chip>
        <Chip
          isActive={chat.paused}
          onClick={() => onChange({ paused: !chat.paused })}
        >
          {chat.paused ? "На паузе" : "Пауза"}
        </Chip>
      </div>
      {chat.own_schedule ? (
        <ScheduleFields
          schedule={chat.own_schedule}
          onChange={(own_schedule) => onChange({ own_schedule })}
        />
      ) : null}
      {error ? <p className="text-xs text-danger">{error}</p> : null}
    </li>
  );
}
