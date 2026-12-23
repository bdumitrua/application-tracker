import { LogOut } from "lucide-react";
import { useState } from "react";
import { toast } from "@/lib/toast";
import { errorMessage } from "@/lib/api";
import { useLogout } from "@/lib/queries";
import { cn } from "@/lib/cn";
import { hasUnsavedChanges } from "@/lib/unsavedChanges";
import { ConfirmDialog } from "../ui/ConfirmDialog";

type Props = { className?: string };

export function LogoutButton({ className }: Props) {
  const logout = useLogout();
  const [isAsking, setIsAsking] = useState(false);
  const isLeaving = logout.isPending || logout.isSuccess;

  function signOut() {
    logout.mutate(undefined, {
      onError: (error) => toast.error(errorMessage(error)),
    });
  }

  return (
    <>
      <button
        type="button"
        // asked before the request: after it the session is gone
        onClick={() => (hasUnsavedChanges() ? setIsAsking(true) : signOut())}
        disabled={isLeaving}
        className={cn(
          "flex h-9 items-center gap-2.5 rounded-lg px-2.5 text-sm text-fg-muted transition-colors hover:bg-surface-2 hover:text-fg disabled:opacity-50",
          className,
        )}
      >
        <LogOut className="size-4" />
        Выйти
      </button>
      <ConfirmDialog
        isOpen={isAsking}
        onOpenChange={setIsAsking}
        title="Выйти без сохранения?"
        description="Несохранённые изменения пропадут."
        confirmLabel="Выйти"
        isPending={isLeaving}
        onConfirm={signOut}
      />
    </>
  );
}
