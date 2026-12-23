import { ExternalLink } from "lucide-react";
import type { ApplicationForm } from "@/hooks/useApplicationForm";
import { cn } from "@/lib/cn";
import { safeHref } from "@/lib/format";
import { STAGE_COLOR_CLASSES } from "@/lib/labels";
import type { Status } from "@/lib/types";
import { Chip } from "../ui/Chip";
import { Field } from "../ui/Field";
import { Input } from "../ui/Input";
import { FormSection } from "./FormSection";

type Props = { form: ApplicationForm; statuses: Status[] };

export function MainSection({ form, statuses }: Props) {
  const { draft, errors, set } = form;
  const href = safeHref(draft.vacancy_url);

  return (
    <FormSection title="Вакансия">
      <div className="grid gap-4 sm:grid-cols-2">
        <Field
          label="Должность *"
          error={errors.job_title}
          className="sm:col-span-2"
        >
          <Input
            value={draft.job_title}
            onChange={(e) => set("job_title", e.target.value)}
            aria-invalid={Boolean(errors.job_title)}
            placeholder="Senior PHP Developer"
            autoFocus={draft.job_title === ""}
          />
        </Field>
        <Field
          label="Ссылка на вакансию"
          error={errors.vacancy_url}
          className="sm:col-span-2"
          action={
            href ? (
              <a
                href={href}
                target="_blank"
                rel="noreferrer"
                className="inline-flex items-center gap-1 text-xs text-accent hover:underline"
              >
                Открыть <ExternalLink className="size-3" />
              </a>
            ) : null
          }
        >
          <Input
            type="url"
            value={draft.vacancy_url ?? ""}
            onChange={(e) => set("vacancy_url", e.target.value)}
            aria-invalid={Boolean(errors.vacancy_url)}
            placeholder="https://"
          />
        </Field>
        <Field
          label="Статус"
          error={errors.status_id}
          className="sm:col-span-2"
        >
          <div className="flex flex-wrap gap-1.5">
            {statuses.map((status) => (
              <Chip
                key={status.id}
                isActive={draft.status_id === status.id}
                onClick={() => set("status_id", status.id)}
              >
                <span
                  className={cn(
                    "size-2 rounded-full",
                    STAGE_COLOR_CLASSES[status.color].dot,
                  )}
                />
                {status.name}
              </Chip>
            ))}
          </div>
        </Field>
      </div>
    </FormSection>
  );
}
