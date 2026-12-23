import type { ApplicationForm } from "@/hooks/useApplicationForm";
import { parseNumber } from "@/lib/applicationDraft";
import { CURRENCY_SYMBOLS, WORK_FORMAT_LABELS } from "@/lib/labels";
import { CURRENCIES, WORK_FORMATS } from "@/lib/types";
import { Chip } from "../ui/Chip";
import { Field } from "../ui/Field";
import { Input } from "../ui/Input";
import { FormSection } from "./FormSection";

type Props = { form: ApplicationForm };

export function TermsSection({ form }: Props) {
  const { draft, errors, set } = form;
  const salaryError =
    errors.salary_from ?? errors.salary_to ?? errors.salary_currency;

  return (
    <FormSection title="Условия">
      <div className="grid gap-4 sm:grid-cols-2">
        <Field
          label="Формат работы"
          error={errors.work_format}
          className="sm:col-span-2"
        >
          <div className="flex flex-wrap gap-1.5">
            {WORK_FORMATS.map((format) => (
              <Chip
                key={format}
                isActive={draft.work_format === format}
                onClick={() =>
                  set(
                    "work_format",
                    draft.work_format === format ? null : format,
                  )
                }
              >
                {WORK_FORMAT_LABELS[format]}
              </Chip>
            ))}
          </div>
        </Field>
        <Field label="Зарплата" error={salaryError} className="sm:col-span-2">
          <div className="flex flex-wrap items-center gap-2">
            <Input
              type="number"
              min={0}
              inputMode="numeric"
              className="w-32 sm:w-36"
              placeholder="от"
              value={draft.salary_from ?? ""}
              onChange={(e) => set("salary_from", parseNumber(e.target.value))}
              aria-invalid={Boolean(errors.salary_from)}
            />
            <span className="text-fg-subtle">—</span>
            <Input
              type="number"
              min={0}
              inputMode="numeric"
              className="w-32 sm:w-36"
              placeholder="до"
              value={draft.salary_to ?? ""}
              onChange={(e) => set("salary_to", parseNumber(e.target.value))}
              aria-invalid={Boolean(errors.salary_to)}
            />
            <div className="flex gap-1">
              {CURRENCIES.map((currency) => (
                <Chip
                  key={currency}
                  isActive={draft.salary_currency === currency}
                  onClick={() => set("salary_currency", currency)}
                  className="w-10 justify-center px-0"
                  aria-label={currency}
                >
                  {CURRENCY_SYMBOLS[currency]}
                </Chip>
              ))}
            </div>
          </div>
        </Field>
      </div>
    </FormSection>
  );
}
