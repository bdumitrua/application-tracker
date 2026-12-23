import { CircleAlert, CircleCheck } from "lucide-react";
import type { ReactNode } from "react";

type Props = { isConfigured: boolean; children: ReactNode };

/** Whether Telegram can send reminders, and how to set it up */
export function TelegramStatus({ isConfigured, children }: Props) {
  return (
    <div className="flex flex-col gap-2 rounded-xl border border-border bg-surface-2 p-3">
      <p className="flex items-center gap-2 text-sm font-medium">
        {isConfigured ? (
          <>
            <CircleCheck className="size-4 text-success" />
            Telegram подключён
          </>
        ) : (
          <>
            <CircleAlert className="size-4 text-danger" />
            Telegram не настроен
          </>
        )}
      </p>
      {isConfigured ? null : (
        <ol className="list-decimal pl-5 text-sm text-fg-muted">
          <li>Создайте бота у @BotFather и скопируйте токен.</li>
          <li>
            Впишите токен в TRACKER_TELEGRAM_BOT_TOKEN в файле tracker.env и
            перезапустите трекер.
          </li>
          <li>Напишите боту /start.</li>
          <li>
            Узнайте свой chat id (например, у @userinfobot) и впишите его в поле
            «Chat ID» ниже.
          </li>
        </ol>
      )}
      <div>{children}</div>
    </div>
  );
}
