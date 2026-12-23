import { LoaderCircle } from "lucide-react";
import type { ReactNode } from "react";
import { Button } from "./Button";

type Props = {
  kind: "loading" | "error" | "empty";
  text?: string;
  onRetry?: () => void;
  action?: ReactNode;
};

/** Loading, error, and empty states of a screen, in one look */
export function StateMessage({ kind, text, onRetry, action }: Props) {
  return (
    <div className="flex flex-1 flex-col items-center justify-center gap-3 p-8 text-center">
      {kind === "loading" ? (
        <LoaderCircle className="size-6 animate-spin text-fg-subtle" />
      ) : (
        <p
          className={
            kind === "error" ? "text-sm text-danger" : "text-sm text-fg-muted"
          }
        >
          {text}
        </p>
      )}
      {onRetry ? (
        <Button size="sm" onClick={onRetry}>
          Повторить
        </Button>
      ) : null}
      {action}
    </div>
  );
}
