import { ExternalLink } from "lucide-react";
import type { CompanyForm } from "@/hooks/useCompanyForm";
import { safeHref } from "@/lib/format";
import { FormSection } from "../application/FormSection";
import { Field } from "../ui/Field";
import { Input } from "../ui/Input";

type Props = {
  form: CompanyForm;
  /** countries already used, offered as suggestions */
  countries: string[];
};

const COUNTRY_LIST_ID = "company-countries";

export function CompanyMainSection({ form, countries }: Props) {
  const { draft, errors, set } = form;
  const href = safeHref(draft.website);

  return (
    <FormSection title="Компания">
      <div className="grid gap-4 sm:grid-cols-2">
        <Field label="Название *" error={errors.name}>
          <Input
            value={draft.name}
            onChange={(e) => set("name", e.target.value)}
            aria-invalid={Boolean(errors.name)}
            placeholder="Например, Яндекс"
            autoFocus={draft.name === ""}
          />
        </Field>
        <Field
          label="Сайт"
          error={errors.website}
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
            value={draft.website ?? ""}
            onChange={(e) => set("website", e.target.value)}
            aria-invalid={Boolean(errors.website)}
            placeholder="https://"
          />
        </Field>
        <Field label="Страна" error={errors.country}>
          <Input
            value={draft.country ?? ""}
            onChange={(e) => set("country", e.target.value)}
            list={COUNTRY_LIST_ID}
            placeholder="Россия"
          />
          <datalist id={COUNTRY_LIST_ID}>
            {countries.map((country) => (
              <option key={country} value={country} />
            ))}
          </datalist>
        </Field>
        <Field label="Город" error={errors.city}>
          <Input
            value={draft.city ?? ""}
            onChange={(e) => set("city", e.target.value)}
            placeholder="Москва"
          />
        </Field>
      </div>
    </FormSection>
  );
}
