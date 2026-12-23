import { Link } from "react-router";
import type { ApplicationForm } from "@/hooks/useApplicationForm";
import { resumeOptions, sentResumes } from "@/lib/resumePicker";
import type { ApplicationResume, Dictionaries } from "@/lib/types";
import { Chip } from "../ui/Chip";
import { Field } from "../ui/Field";
import { Input } from "../ui/Input";
import { OptionPicker } from "../ui/OptionPicker";
import { FormSection } from "./FormSection";

type Props = {
  form: ApplicationForm;
  dictionaries: Dictionaries;
  /** versions the saved application was sent with */
  sent: ApplicationResume[];
};

export function ResponseSection({ form, dictionaries, sent }: Props) {
  const { draft, errors, set } = form;
  const options = resumeOptions(dictionaries.resumes, draft.resume_ids);
  const sentVersions = sentResumes(
    sent,
    dictionaries.resumes,
    draft.resume_ids,
  );

  return (
    <FormSection title="Отклик">
      <div className="grid gap-4 sm:grid-cols-2">
        <Field
          label="Источник"
          error={errors.source_id}
          className="sm:col-span-2"
        >
          <div className="flex flex-wrap gap-1.5">
            {dictionaries.sources.map((source) => (
              <Chip
                key={source.id}
                isActive={draft.source_id === source.id}
                onClick={() =>
                  set(
                    "source_id",
                    draft.source_id === source.id ? null : source.id,
                  )
                }
              >
                {source.name}
              </Chip>
            ))}
            {dictionaries.sources.length === 0 ? (
              <span className="text-sm text-fg-subtle">
                Источники добавляются в настройках
              </span>
            ) : null}
          </div>
        </Field>
        <Field label="Дата отклика" error={errors.applied_at}>
          <Input
            type="date"
            value={draft.applied_at ?? ""}
            onChange={(e) => set("applied_at", e.target.value)}
          />
        </Field>
        <Field
          label="Резюме"
          error={errors.resume_ids}
          action={
            <Link
              to="/resumes"
              className="text-xs text-fg-subtle hover:text-fg"
            >
              Список
            </Link>
          }
        >
          <OptionPicker
            options={options}
            value={draft.resume_ids}
            onChange={(ids) => set("resume_ids", ids)}
            isMultiple
            placeholder="Какое резюме отправил"
            emptyText="Резюме добавляются на вкладке «Резюме»"
          />
          {sentVersions.length > 0 ? (
            <p className="mt-1.5 flex flex-wrap gap-x-3 gap-y-1 text-xs text-fg-subtle">
              {sentVersions.map((version) => (
                <Link
                  key={version.id}
                  to={version.href}
                  className="hover:text-accent hover:underline"
                >
                  {version.label}
                </Link>
              ))}
            </p>
          ) : null}
        </Field>
      </div>
    </FormSection>
  );
}
