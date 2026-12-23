import { X } from "lucide-react";
import type { FieldValuesForm } from "@/hooks/useRecordForm";
import type { CustomField } from "@/lib/types";
import { Field } from "../ui/Field";
import { AddFieldMenu } from "./AddFieldMenu";
import { FieldValueInput } from "./FieldValueInput";
import { FormSection } from "./FormSection";

type Props = {
  form: FieldValuesForm;
  fields: CustomField[];
};

/** Fields from the catalog attached to this record, in catalog order */
export function CustomFieldsSection({ form, fields }: Props) {
  const values = form.draft.field_values;
  const attached = fields.filter((field) => field.id in values);
  const available = fields.filter((field) => !(field.id in values));
  const errorOf = (id: number) =>
    Object.entries(form.errors).find(([key]) =>
      key.startsWith(`field_values.${id}`),
    )?.[1];

  return (
    <FormSection
      title="Дополнительные поля"
      action={<AddFieldMenu fields={available} onAdd={form.attachField} />}
    >
      {attached.length === 0 ? (
        <p className="text-sm text-fg-subtle">
          Полей нет. Добавьте нужные из каталога — у каждой записи свой набор.
        </p>
      ) : (
        <div className="grid gap-4 sm:grid-cols-2">
          {attached.map((field) => (
            <Field
              key={field.id}
              label={field.name}
              error={errorOf(field.id)}
              className={
                field.type === "text" || field.type === "radio"
                  ? "sm:col-span-2"
                  : undefined
              }
              action={
                <button
                  type="button"
                  onClick={() => form.detachField(field.id)}
                  aria-label={`Убрать поле «${field.name}»`}
                  className="rounded p-0.5 text-fg-subtle hover:text-danger"
                >
                  <X className="size-3.5" />
                </button>
              }
            >
              <FieldValueInput
                field={field}
                value={values[field.id] ?? null}
                onChange={(value) => form.setFieldValue(field.id, value)}
                isInvalid={Boolean(errorOf(field.id))}
              />
            </Field>
          ))}
        </div>
      )}
    </FormSection>
  );
}
