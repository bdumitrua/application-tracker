import type { ActionForm } from "@/hooks/useActionForm";
import { INTERVIEW_FORMAT_LABELS, INTERVIEW_STAGE_LABELS } from "@/lib/labels";
import { INTERVIEW_FORMATS, INTERVIEW_STAGES } from "@/lib/types";
import { Chip } from "../ui/Chip";
import { Field } from "../ui/Field";
import { Input } from "../ui/Input";
import { Textarea } from "../ui/Textarea";
import { LinkAction } from "./LinkAction";

type Props = { form: ActionForm };

const RATINGS = [1, 2, 3, 4, 5];

export function InterviewFields({ form }: Props) {
  const { draft, errors, setDetail } = form;
  const details = draft.details;

  return (
    <div className="grid gap-4 sm:grid-cols-2">
      <Field
        label="Этап"
        error={errors["details.stage"]}
        className="sm:col-span-2"
      >
        <div className="flex flex-wrap gap-1.5">
          {INTERVIEW_STAGES.map((stage) => (
            <Chip
              key={stage}
              isActive={details.stage === stage}
              onClick={() =>
                setDetail("stage", details.stage === stage ? null : stage)
              }
            >
              {INTERVIEW_STAGE_LABELS[stage]}
            </Chip>
          ))}
        </div>
      </Field>
      <Field label="Формат" error={errors["details.format"]}>
        <div className="flex flex-wrap gap-1.5">
          {INTERVIEW_FORMATS.map((format) => (
            <Chip
              key={format}
              isActive={details.format === format}
              onClick={() =>
                setDetail("format", details.format === format ? null : format)
              }
            >
              {INTERVIEW_FORMAT_LABELS[format]}
            </Chip>
          ))}
        </div>
      </Field>
      <Field
        label={details.format === "office" ? "Адрес" : "Ссылка или адрес"}
        error={errors["details.location"]}
        action={<LinkAction value={details.location} />}
      >
        <Input
          value={details.location ?? ""}
          onChange={(e) => setDetail("location", e.target.value)}
          placeholder="https://meet.google.com/…"
        />
      </Field>
      <Field
        label="Итог"
        error={errors["details.outcome"]}
        className="sm:col-span-2"
      >
        <Textarea
          value={details.outcome ?? ""}
          onChange={(e) => setDetail("outcome", e.target.value)}
          placeholder="Что спрашивали, как прошло, что дальше"
        />
      </Field>
      <Field label="Впечатление" error={errors["details.rating"]}>
        <div className="flex gap-1.5">
          {RATINGS.map((rating) => (
            <Chip
              key={rating}
              isActive={details.rating === rating}
              onClick={() =>
                setDetail("rating", details.rating === rating ? null : rating)
              }
              className="w-9 justify-center px-0"
            >
              {rating}
            </Chip>
          ))}
        </div>
      </Field>
    </div>
  );
}
