import { CircleAlert, CircleCheck } from "lucide-react";
import { errorMessage } from "@/lib/api";
import { blockingError } from "@/lib/loadState";
import { useTelegramAccount } from "@/lib/mailingQueries";

const LOGIN_COMMAND = "./tracker telegram login <email>";

/** MAIL-1: which account sends, or how to connect one */
export function TelegramAccountNotice() {
  const account = useTelegramAccount();
  const error = blockingError(account);

  if (error) {
    return <p className="text-sm text-danger">{errorMessage(error)}</p>;
  }
  if (!account.data) return null;
  const { connected, name, username } = account.data;

  if (connected) {
    return (
      <p className="flex items-center gap-2 text-sm text-fg-muted">
        <CircleCheck className="size-4 shrink-0 text-success" />
        Отправляет {name ?? "аккаунт Telegram"}
        {username ? ` (@${username})` : ""}
      </p>
    );
  }

  return (
    <div className="flex flex-col gap-2 rounded-xl border border-danger/40 bg-danger/10 p-3 text-sm">
      <p className="flex items-center gap-2 font-medium">
        <CircleAlert className="size-4 shrink-0 text-danger" />
        Аккаунт Telegram не подключён, рассылки не отправляются
      </p>
      <p className="text-fg-muted">
        Впишите TRACKER_TELEGRAM_API_ID и TRACKER_TELEGRAM_API_HASH (с
        my.telegram.org) в файл tracker.env, перезапустите трекер и войдите в
        аккаунт командой в его папке:
      </p>
      <code className="rounded-lg bg-surface-2 px-2 py-1.5 font-mono text-xs wrap-anywhere select-all">
        {LOGIN_COMMAND}
      </code>
    </div>
  );
}
