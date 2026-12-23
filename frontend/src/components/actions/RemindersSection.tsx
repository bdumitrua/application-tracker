import { Bell, CheckCheck, Plus, X } from "lucide-react";
import type { ActionForm } from "@/hooks/useActionForm";
import { todayIso } from "@/lib/format";
import { errorAt } from "@/lib/fieldErrors";
import { joinMoment, MAX_REMINDERS, splitMoment } from "@/lib/reminders";
import type { ReminderInput } from "@/lib/types";
import { FormSection } from "../application/FormSection";
import { Button } from "../ui/Button";
import { Input } from "../ui/Input";
import { OffsetInput } from "./OffsetInput";

type Props = { form: ActionForm; sentIds: number[]; allDayTime: string };

let nextKey = 1;
const newKey = () => `new-${nextKey++}`;

/**
 * Telegram reminders: "за N до" or an exact local date and time. Both kinds
 * are always available; a task without time counts from the all-day time.
 */
export function RemindersSection({ form, sentIds, allDayTime }: Props) {
  const { draft, errors, set } = form;
  const isAllDay = !draft.time;
  const rows = draft.reminders;
  const keyOf = (r: ReminderInput) => r.key ?? `id-${r.id}`;

  const update = (key: string, patch: Partial<ReminderInput>) =>
    set(
      "reminders",
      rows.map((r) => (keyOf(r) === key ? { ...r, ...patch } : r)),
    );
  const add = (reminder: ReminderInput) =>
    set("reminders", [...rows, { ...reminder, key: newKey() }]);
  const remove = (key: string) =>
    set(
      "reminders",
      rows.filter((r) => keyOf(r) !== key),
    );
  const errorOf = (index: number) => errorAt(errors, `reminders.${index}`);
  const moveMoment = (
    reminder: ReminderInput,
    part: { date?: string; time?: string },
  ) =>
    update(keyOf(reminder), {
      at: joinMoment({ ...splitMoment(reminder.at ?? ""), ...part }),
    });

  return (
    <FormSection title="Напоминания в Telegram">
      <div className="flex flex-col gap-2">
        <p className="text-sm text-fg-subtle">
          {!draft.date
            ? "Напоминания «за … до» сработают, когда у задачи появится дата."
            : isAllDay
              ? `Время не указано — «за … до» считается от ${allDayTime}.`
              : "«За … до» считается от времени начала."}
        </p>
        {rows.map((reminder, index) => (
          <div key={keyOf(reminder)} className="flex flex-col gap-1">
            <div className="flex items-center gap-2">
              <Bell className="size-4 shrink-0 text-fg-subtle" />
              {reminder.at !== null ? (
                <div className="flex flex-wrap gap-1.5">
                  <Input
                    type="date"
                    value={splitMoment(reminder.at).date}
                    onChange={(e) =>
                      moveMoment(reminder, { date: e.target.value })
                    }
                    className="h-8 w-40"
                  />
                  <Input
                    type="time"
                    value={splitMoment(reminder.at).time}
                    onChange={(e) =>
                      moveMoment(reminder, { time: e.target.value })
                    }
                    className="h-8 w-28"
                  />
                </div>
              ) : (
                <OffsetInput
                  minutes={reminder.offset_minutes ?? 0}
                  onChange={(minutes) =>
                    update(keyOf(reminder), { offset_minutes: minutes })
                  }
                />
              )}
              {reminder.id !== undefined && sentIds.includes(reminder.id) ? (
                <CheckCheck
                  className="size-4 shrink-0 text-success"
                  aria-label="Отправлено"
                />
              ) : null}
              <Button
                size="icon-sm"
                variant="ghost"
                aria-label="Убрать напоминание"
                onClick={() => remove(keyOf(reminder))}
                className="ml-auto"
              >
                <X />
              </Button>
            </div>
            {errorOf(index) ? (
              <span className="pl-6 text-xs text-danger">{errorOf(index)}</span>
            ) : null}
          </div>
        ))}
        {rows.length < MAX_REMINDERS ? (
          <div className="flex flex-wrap gap-1.5 pt-1">
            <Button
              size="sm"
              variant="ghost"
              onClick={() =>
                add({ offset_minutes: isAllDay ? 1440 : 60, at: null })
              }
            >
              <Plus />
              За … до
            </Button>
            <Button
              size="sm"
              variant="ghost"
              onClick={() =>
                add({
                  offset_minutes: null,
                  at: joinMoment({
                    date: draft.date || todayIso(),
                    time: draft.time || allDayTime,
                  }),
                })
              }
            >
              <Plus />В точное время
            </Button>
          </div>
        ) : null}
        {errors.reminders ? (
          <span className="text-xs text-danger">{errors.reminders}</span>
        ) : null}
      </div>
    </FormSection>
  );
}
