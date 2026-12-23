import { Plus, X } from "lucide-react";
import { ACTION_TYPE_LABELS } from "@/lib/labels";
import { MAX_REMINDERS } from "@/lib/reminders";
import { ACTION_TYPES, type ActionType } from "@/lib/types";
import { OffsetInput } from "../actions/OffsetInput";
import { ActionTypeBadge } from "../actions/ActionTypeBadge";
import { Button } from "../ui/Button";

type Props = {
  defaults: Record<ActionType, number[]>;
  onChange: (type: ActionType, offsets: number[]) => void;
};

/** Reminders a new action of each type starts with */
export function ReminderDefaults({ defaults, onChange }: Props) {
  return (
    <div className="flex flex-col gap-3">
      <div>
        <h3 className="text-sm font-medium">Напоминания по умолчанию</h3>
        <p className="text-xs text-fg-subtle">
          Подставляются в новую задачу; там их можно поменять.
        </p>
      </div>
      {ACTION_TYPES.map((type) => {
        const offsets = defaults[type] ?? [];
        return (
          <div key={type} className="flex flex-col gap-1.5">
            <div className="flex items-center gap-2 text-sm">
              <ActionTypeBadge type={type} isLabelShown />
              {offsets.length < MAX_REMINDERS ? (
                <Button
                  size="sm"
                  variant="ghost"
                  onClick={() => onChange(type, [...offsets, 60])}
                  className="ml-auto"
                >
                  <Plus />
                  Добавить
                </Button>
              ) : null}
            </div>
            {offsets.length === 0 ? (
              <p className="pl-1 text-xs text-fg-subtle">Без напоминаний</p>
            ) : (
              offsets.map((minutes, index) => (
                // positions are the identity here: the list is a few numbers
                <div
                  key={`${type}-${index}`}
                  className="flex items-center gap-2 pl-1"
                >
                  <OffsetInput
                    minutes={minutes}
                    onChange={(next) =>
                      onChange(
                        type,
                        offsets.map((m, i) => (i === index ? next : m)),
                      )
                    }
                  />
                  <Button
                    size="icon-sm"
                    variant="ghost"
                    aria-label={`Убрать напоминание «${ACTION_TYPE_LABELS[type]}»`}
                    onClick={() =>
                      onChange(
                        type,
                        offsets.filter((_, i) => i !== index),
                      )
                    }
                  >
                    <X />
                  </Button>
                </div>
              ))
            )}
          </div>
        );
      })}
    </div>
  );
}
