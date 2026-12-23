import { LoaderCircle, MoreHorizontal } from "lucide-react";
import { DropdownMenu } from "radix-ui";
import type { HeaderAction } from "@/hooks/useMailingActions";
import { Button } from "../ui/Button";

type Props = { actions: HeaderAction[] };

/** The actions of the card header under one button: a phone has no room for a row of icons */
export function HeaderActionsMenu({ actions }: Props) {
  const isPending = actions.some((action) => action.isPending);

  return (
    <DropdownMenu.Root modal={false}>
      <DropdownMenu.Trigger asChild>
        <Button
          variant="ghost"
          size="icon"
          aria-label="Действия"
          className="relative before:absolute before:-inset-1.5"
        >
          {isPending ? (
            <LoaderCircle className="animate-spin" />
          ) : (
            <MoreHorizontal />
          )}
        </Button>
      </DropdownMenu.Trigger>
      <DropdownMenu.Portal>
        <DropdownMenu.Content
          align="end"
          sideOffset={8}
          className="z-50 min-w-56 origin-(--radix-dropdown-menu-content-transform-origin) animate-pop-in rounded-xl border border-border bg-surface-2 p-1.5 shadow-2xl"
        >
          {actions.map(({ label, icon: Icon, onClick, ...action }) => (
            <DropdownMenu.Item
              key={label}
              disabled={action.isPending || action.blockedBy !== undefined}
              onSelect={onClick}
              className="flex min-h-11 cursor-pointer items-center gap-3 rounded-md px-3 py-2 text-sm outline-none data-[disabled]:cursor-default data-[disabled]:opacity-50 data-[highlighted]:bg-surface-3"
            >
              <Icon className="size-4 shrink-0 text-fg-muted" />
              <span className="min-w-0">
                {label}
                {action.blockedBy ? (
                  <span className="block text-xs text-fg-muted">
                    {action.blockedBy}
                  </span>
                ) : null}
              </span>
            </DropdownMenu.Item>
          ))}
        </DropdownMenu.Content>
      </DropdownMenu.Portal>
    </DropdownMenu.Root>
  );
}
