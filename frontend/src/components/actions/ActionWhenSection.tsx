import type { ActionForm } from "@/hooks/useActionForm";
import { parseNumber } from "@/lib/applicationDraft";
import type { ActionType } from "@/lib/types";
import { FormSection } from "../application/FormSection";
import { Field } from "../ui/Field";
import { Input } from "../ui/Input";

type Props = { form: ActionForm };

const DATE_LABEL: Record<ActionType, string> = {
  interview: "Дата *",
  test_task: "Дедлайн *",
  reach_out: "До какого числа *",
  follow_up: "Когда проверить *",
  other: "Дата",
};

/** Date and time; no time makes an all-day action */
export function ActionWhenSection({ form }: Props) {
  const { draft, errors, set } = form;
  const isInterview = draft.type === "interview";

  return (
    <FormSection title="Когда">
      <div className="grid gap-4 sm:grid-cols-3">
        <Field label={DATE_LABEL[draft.type]} error={errors.date}>
          <Input
            type="date"
            value={draft.date ?? ""}
            onChange={(e) => set("date", e.target.value)}
            aria-invalid={Boolean(errors.date)}
          />
        </Field>
        <Field
          label={isInterview ? "Время *" : "Время"}
          error={errors.time}
          hint={isInterview ? undefined : "Пусто — на весь день"}
        >
          <Input
            type="time"
            value={draft.time ?? ""}
            onChange={(e) => set("time", e.target.value)}
            aria-invalid={Boolean(errors.time)}
            disabled={!draft.date}
          />
        </Field>
        {isInterview ? (
          <Field label="Длительность, мин" error={errors.duration_minutes}>
            <Input
              type="number"
              min={5}
              step={5}
              value={draft.duration_minutes ?? ""}
              onChange={(e) =>
                set("duration_minutes", parseNumber(e.target.value))
              }
              aria-invalid={Boolean(errors.duration_minutes)}
            />
          </Field>
        ) : null}
      </div>
    </FormSection>
  );
}
