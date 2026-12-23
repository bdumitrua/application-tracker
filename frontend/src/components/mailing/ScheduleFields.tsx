import { parseNumber } from "@/lib/applicationDraft";
import { todayIso } from "@/lib/format";
import { SCHEDULE_TYPE_LABELS } from "@/lib/labels";
import { scheduleSummary, switchScheduleType } from "@/lib/mailingDraft";
import { useSettings } from "@/lib/queries";
import { WEEKDAYS } from "@/lib/recurrence";
import { SCHEDULE_TYPES, type Schedule } from "@/lib/types";
import { Chip } from "../ui/Chip";
import { Field } from "../ui/Field";
import { Input } from "../ui/Input";

type Props = {
  schedule: Schedule;
  onChange: (schedule: Schedule) => void;
  error?: string;
};

/** MAIL-12: every N days, chosen weekdays, or once; always at a time */
export function ScheduleFields({ schedule, onChange, error }: Props) {
  const settings = useSettings();
  const zone = settings.data?.timezone ?? "UTC";
  const update = (patch: Partial<Schedule>) =>
    onChange({ ...schedule, ...patch });
  const toggleDay = (day: number) =>
    update({
      weekdays: schedule.weekdays.includes(day)
        ? schedule.weekdays.filter((d) => d !== day)
        : [...schedule.weekdays, day],
    });

  return (
    <div className="flex flex-col gap-4">
      <div className="flex flex-wrap gap-1.5">
        {SCHEDULE_TYPES.map((type) => (
          <Chip
            key={type}
            isActive={schedule.type === type}
            onClick={() =>
              onChange(switchScheduleType(schedule, type, todayIso()))
            }
          >
            {SCHEDULE_TYPE_LABELS[type]}
          </Chip>
        ))}
      </div>
      {schedule.type === "interval" ? (
        <div className="grid gap-4 sm:grid-cols-2">
          <Field label="Каждые, дней">
            <Input
              type="number"
              min={1}
              max={365}
              value={schedule.every_days ?? ""}
              onChange={(e) =>
                update({ every_days: parseNumber(e.target.value) })
              }
            />
          </Field>
          <Field label="Начиная с">
            <Input
              type="date"
              value={schedule.start_date ?? ""}
              onChange={(e) => update({ start_date: e.target.value || null })}
            />
          </Field>
        </div>
      ) : null}
      {schedule.type === "weekdays" ? (
        <Field label="Дни">
          <div className="flex flex-wrap gap-1.5">
            {WEEKDAYS.map((w) => (
              <Chip
                key={w.day}
                isActive={schedule.weekdays.includes(w.day)}
                onClick={() => toggleDay(w.day)}
                className="w-11 justify-center px-0"
              >
                {w.short}
              </Chip>
            ))}
          </div>
        </Field>
      ) : null}
      <div className="grid gap-4 sm:grid-cols-2">
        {schedule.type === "once" ? (
          <Field label="Дата">
            <Input
              type="date"
              value={schedule.date ?? ""}
              onChange={(e) => update({ date: e.target.value || null })}
            />
          </Field>
        ) : null}
        <Field label="Время" hint={`Часовой пояс: ${zone}`}>
          <Input
            type="time"
            value={schedule.time}
            onChange={(e) => update({ time: e.target.value || "10:00" })}
          />
        </Field>
      </div>
      {error ? (
        <p className="text-xs text-danger">{error}</p>
      ) : (
        <p className="text-sm text-fg-muted">{scheduleSummary(schedule)}</p>
      )}
    </div>
  );
}
