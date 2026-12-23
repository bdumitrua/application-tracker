import { LoaderCircle } from "lucide-react";
import { useState } from "react";
import type { ApplicationForm } from "@/hooks/useApplicationForm";
import { errorMessage } from "@/lib/api";
import { useCompany, useCompanyOptions } from "@/lib/queries";
import { CompanySummary } from "../company/CompanySummary";
import { ContactValue } from "../company/ContactValue";
import { Button } from "../ui/Button";
import { Field } from "../ui/Field";
import { OptionPicker } from "../ui/OptionPicker";
import { FormSection } from "./FormSection";

type Props = { form: ApplicationForm };

/** The application's company: its basics, a switch, and contacts to link */
export function CompanyBlock({ form }: Props) {
  const { draft, errors, set } = form;
  const [isChanging, setIsChanging] = useState(false);
  const company = useCompany(draft.company_id);
  const options = useCompanyOptions();
  const contacts = company.data?.contacts ?? [];
  const linked = contacts.filter((c) => draft.contact_ids.includes(c.id));

  const handleCompanyChange = (ids: number[]) => {
    if (ids[0] === undefined) return;
    if (ids[0] !== draft.company_id) {
      set("company_id", ids[0]);
      // contacts belong to the old company
      set("contact_ids", []);
    }
    setIsChanging(false);
  };

  return (
    <FormSection
      title="Компания"
      action={
        <Button
          size="sm"
          variant="ghost"
          onClick={() => setIsChanging(!isChanging)}
        >
          {isChanging ? "Отмена" : "Сменить"}
        </Button>
      }
    >
      <div className="flex flex-col gap-4">
        {isChanging ? (
          <OptionPicker
            options={(options.data?.companies ?? []).map((c) => ({
              id: c.id,
              label: c.name,
            }))}
            value={[draft.company_id]}
            onChange={handleCompanyChange}
            isMultiple={false}
            placeholder="Выберите компанию"
            emptyText="Не найдено"
          />
        ) : null}
        {company.error ? (
          <p className="text-sm text-danger">{errorMessage(company.error)}</p>
        ) : company.data ? (
          <CompanySummary company={company.data} />
        ) : (
          <LoaderCircle className="size-5 animate-spin text-fg-subtle" />
        )}
        {errors.company_id ? (
          <p className="text-xs text-danger">{errors.company_id}</p>
        ) : null}
        <Field label="Контакты по отклику" error={errors.contact_ids}>
          <OptionPicker
            options={contacts.map((c) => ({
              id: c.id,
              label: c.value ? `${c.name} · ${c.value}` : c.name,
            }))}
            value={draft.contact_ids}
            onChange={(ids) => set("contact_ids", ids)}
            isMultiple
            placeholder="С кем общаетесь"
            emptyText="У компании нет контактов — добавьте их на её странице"
          />
        </Field>
        {linked.length > 0 ? (
          <ul className="flex flex-col gap-1 text-sm">
            {linked.map((contact) => (
              <li key={contact.id} className="flex">
                <ContactValue contact={contact} />
              </li>
            ))}
          </ul>
        ) : null}
      </div>
    </FormSection>
  );
}
