import { DropdownMenu } from "radix-ui";
import { Plus, Settings } from "lucide-react";
import { Link } from "react-router";
import { FIELD_TYPE_LABELS } from "@/lib/labels";
import type { CustomField } from "@/lib/types";
import { Button } from "../ui/Button";

type Props = { fields: CustomField[]; onAdd: (field: CustomField) => void };

/** Attaches a field from the catalog to this application */
export function AddFieldMenu({ fields, onAdd }: Props) {
  return (
    <DropdownMenu.Root>
      <DropdownMenu.Trigger asChild>
        <Button size="sm" variant="ghost">
          <Plus />
          Добавить поле
        </Button>
      </DropdownMenu.Trigger>
      <DropdownMenu.Portal>
        <DropdownMenu.Content
          align="end"
          sideOffset={4}
          className="z-50 max-h-80 min-w-60 animate-pop-in overflow-y-auto rounded-xl border border-border bg-surface-2 p-1.5 shadow-2xl"
        >
          {fields.length === 0 ? (
            <p className="px-2 py-2 text-sm text-fg-subtle">
              Все поля уже добавлены
            </p>
          ) : (
            fields.map((field) => (
              <DropdownMenu.Item
                key={field.id}
                onSelect={() => onAdd(field)}
                className="flex cursor-pointer items-center justify-between gap-3 rounded-lg px-2 py-1.5 text-sm outline-none data-[highlighted]:bg-surface-3"
              >
                {field.name}
                <span className="text-xs text-fg-subtle">
                  {FIELD_TYPE_LABELS[field.type]}
                </span>
              </DropdownMenu.Item>
            ))
          )}
          <DropdownMenu.Separator className="my-1 h-px bg-border" />
          <DropdownMenu.Item asChild>
            <Link
              to="/settings#fields"
              className="flex items-center gap-2 rounded-lg px-2 py-1.5 text-sm text-fg-muted outline-none data-[highlighted]:bg-surface-3"
            >
              <Settings className="size-3.5" />
              Настроить поля
            </Link>
          </DropdownMenu.Item>
        </DropdownMenu.Content>
      </DropdownMenu.Portal>
    </DropdownMenu.Root>
  );
}
