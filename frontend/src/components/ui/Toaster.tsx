import { CircleAlert, CircleCheck, X } from "lucide-react";
import { useSyncExternalStore } from "react";
import { cn } from "@/lib/cn";
import {
  dismissToast,
  getServerToasts,
  getToasts,
  subscribeToasts,
} from "@/lib/toast";

export function Toaster() {
  const toasts = useSyncExternalStore(
    subscribeToasts,
    getToasts,
    getServerToasts,
  );
  return (
    <div
      className="pointer-events-none fixed inset-x-3 bottom-20 z-[60] flex flex-col items-center gap-2 sm:inset-x-auto sm:right-5 sm:bottom-5 sm:items-end"
      aria-live="polite"
    >
      {toasts.map((item) => (
        <div
          key={item.id}
          className={cn(
            "pointer-events-auto flex w-full max-w-sm animate-slide-up items-start gap-2.5 rounded-xl border bg-surface-2 px-3.5 py-3 text-sm shadow-xl",
            item.kind === "error" ? "border-danger/40" : "border-border",
          )}
        >
          {item.kind === "error" ? (
            <CircleAlert className="mt-px size-4 shrink-0 text-danger" />
          ) : (
            <CircleCheck className="mt-px size-4 shrink-0 text-success" />
          )}
          <span className="flex-1">{item.text}</span>
          <button
            type="button"
            onClick={() => dismissToast(item.id)}
            className="text-fg-subtle hover:text-fg"
            aria-label="Закрыть"
          >
            <X className="size-4" />
          </button>
        </div>
      ))}
    </div>
  );
}
