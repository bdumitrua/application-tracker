import { LogOut } from "lucide-react";
import { toast } from "@/lib/toast";
import { errorMessage } from "@/lib/api";
import { useLogout } from "@/lib/queries";
import { cn } from "@/lib/cn";

type Props = { className?: string };

export function LogoutButton({ className }: Props) {
  const logout = useLogout();

  function handleClick() {
    logout.mutate(undefined, {
      onError: (error) => toast.error(errorMessage(error)),
    });
  }

  return (
    <button
      type="button"
      onClick={handleClick}
      disabled={logout.isPending || logout.isSuccess}
      className={cn(
        "flex h-9 items-center gap-2.5 rounded-lg px-2.5 text-sm text-fg-muted transition-colors hover:bg-surface-2 hover:text-fg disabled:opacity-50",
        className,
      )}
    >
      <LogOut className="size-4" />
      Выйти
    </button>
  );
}
