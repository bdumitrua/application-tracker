import type { ActionForm } from "@/hooks/useActionForm";
import { parseNumber } from "@/lib/applicationDraft";
import {
  defaultRecurrence,
  recurrenceSummary,
  WEEKDAYS,
} from "@/lib/recurrence";
import type { Recurrence } from "@/lib/types";
import { FormSection } from "../application/FormSection";
import { Chip } from "../ui/Chip";
import { Field } from "../ui/Field";
import { Input } from "../ui/Input";

type Props = { form: ActionForm };

const FREQUENCIES = [
  { value: "daily", label: "дней" },
  { value: "weekly", label: "недель" },
  { value: "monthly", label: "месяцев" },
] as const;

const ENDS = [
  { value: "never", label: "Никогда" },
  { value: "until", label: "До даты" },
  { value: "count", label: "После N раз" },
] as const;

/** The next instance is created when this one is done or cancelled */
export function RecurrenceSection({ form }: Props) {
  const { draft, errors, set } = form;
  const rule = draft.recurrence;
  const update = (patch: Partial<Recurrence>) =>
    rule && set("recurrence", { ...rule, ...patch });
  const errorOf = Object.entries(errors).find(([k]) =>
    k.startsWith("recurrence"),
  )?.[1];

  return (
    <FormSection
      title="Повтор"
      action={
        <Chip
          isActive={rule !== null}
          disabled={!draft.date}
          onClick={() =>
            set("recurrence", rule ? null : defaultRecurrence(draft.date))
          }
          className="h-7 text-xs"
        >
          {rule ? "Повторяется" : "Повторять"}
        </Chip>
      }
    >
      {!rule ? (
        <p className="text-sm text-fg-subtle">
          {draft.date ? "Не повторяется." : "Для повтора нужна дата."}
        </p>
      ) : (
        <div className="flex flex-col gap-4">
          <p className="text-sm text-fg-muted">{recurrenceSummary(rule)}</p>
          <div className="flex flex-wrap items-center gap-1.5 text-sm">
            <span className="text-fg-muted">Каждые</span>
            <Input
              type="number"
              min={1}
              max={99}
              value={rule.interval}
              onChange={(e) =>
                update({ interval: parseNumber(e.target.value) ?? 1 })
              }
              className="h-8 w-16"
              aria-label="Интервал"
            />
            {FREQUENCIES.map((f) => (
              <Chip
                key={f.value}
                isActive={rule.frequency === f.value}
                onClick={() => update({ frequency: f.value })}
                className="h-8"
              >
                {f.label}
              </Chip>
            ))}
          </div>
          {rule.frequency === "weekly" ? (
            <Field label="По дням">
              <div className="flex flex-wrap gap-1.5">
                {WEEKDAYS.map((w) => (
                  <Chip
                    key={w.day}
                    isActive={rule.weekdays.includes(w.day)}
                    onClick={() =>
                      update({
                        weekdays: rule.weekdays.includes(w.day)
                          ? rule.weekdays.filter((d) => d !== w.day)
                          : [...rule.weekdays, w.day],
                      })
                    }
                    className="w-10 justify-center px-0"
                  >
                    {w.short}
                  </Chip>
                ))}
              </div>
            </Field>
          ) : null}
          <Field label="Окончание">
            <div className="flex flex-wrap items-center gap-1.5">
              {ENDS.map((end) => (
                <Chip
                  key={end.value}
                  isActive={rule.ends === end.value}
                  onClick={() => update({ ends: end.value })}
                >
                  {end.label}
                </Chip>
              ))}
              {rule.ends === "until" ? (
                <Input
                  type="date"
                  value={rule.until ?? ""}
                  onChange={(e) => update({ until: e.target.value || null })}
                  className="h-8 w-40"
                />
              ) : null}
              {rule.ends === "count" ? (
                <Input
                  type="number"
                  min={1}
                  value={rule.count ?? ""}
                  onChange={(e) =>
                    update({ count: parseNumber(e.target.value) })
                  }
                  className="h-8 w-20"
                  aria-label="Сколько раз"
                />
              ) : null}
            </div>
          </Field>
          {errorOf ? (
            <span className="text-xs text-danger">{errorOf}</span>
          ) : null}
        </div>
      )}
    </FormSection>
  );
}
