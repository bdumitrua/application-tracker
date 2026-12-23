import type { ApplicationForm } from "@/hooks/useApplicationForm";
import { Field } from "../ui/Field";
import { Textarea } from "../ui/Textarea";
import { FormSection } from "./FormSection";

type Props = { form: ApplicationForm };

export function TextsSection({ form }: Props) {
  const { draft, errors, set } = form;
  return (
    <FormSection title="Тексты">
      <div className="flex flex-col gap-4">
        <Field
          label="Заметка"
          error={errors.notes}
          hint="Мысли, вопросы к собеседованию, договорённости"
        >
          <Textarea
            value={draft.notes ?? ""}
            onChange={(e) => set("notes", e.target.value)}
            className="min-h-28"
          />
        </Field>
        <Field
          label="Текст вакансии"
          error={errors.description}
          hint="Скопируйте описание — по нему работает поиск"
        >
          <Textarea
            value={draft.description ?? ""}
            onChange={(e) => set("description", e.target.value)}
            className="max-h-[60vh] min-h-28"
          />
        </Field>
      </div>
    </FormSection>
  );
}
