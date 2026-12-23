import type { CompanyForm } from "@/hooks/useCompanyForm";
import { FormSection } from "../application/FormSection";
import { Field } from "../ui/Field";
import { Textarea } from "../ui/Textarea";

type Props = { form: CompanyForm };

export function CompanyTextsSection({ form }: Props) {
  const { draft, errors, set } = form;
  return (
    <FormSection title="Тексты">
      <div className="flex flex-col gap-4">
        <Field
          label="О компании"
          error={errors.about}
          hint="Чем занимается, продукт, размер, стек"
        >
          <Textarea
            value={draft.about ?? ""}
            onChange={(e) => set("about", e.target.value)}
            className="min-h-28"
          />
        </Field>
        <Field
          label="Заметка"
          error={errors.notes}
          hint="Отзывы, впечатления, что важно помнить"
        >
          <Textarea
            value={draft.notes ?? ""}
            onChange={(e) => set("notes", e.target.value)}
            className="min-h-24"
          />
        </Field>
      </div>
    </FormSection>
  );
}
